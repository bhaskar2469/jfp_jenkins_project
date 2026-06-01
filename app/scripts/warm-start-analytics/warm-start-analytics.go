package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	amodels "jfsentrytech/models/api"
	dmodels "jfsentrytech/models/db"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	esapi "github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

const (
	WARM_START_ANALYTICS_INDEX = "warm_start_analytics"
	STATUS_CATEGORY_RED        = "red"
	STATUS_CATEGORY_YELLOW     = "yellow"
	STATUS_CATEGORY_GREEN      = "green"

	OBSERVATION_WINDOW_MINUTES = 60

	OutcomeTrueSuccess = "true_success"
	OutcomeBounced     = "bounced"
	OutcomeFailed      = "failed"
	DEVICE_TYPE_SSOM   = "SSOM"
	DEVICE_TYPE_OMNIA  = "OMNIA"

	WARM_START_PROGRESS_LOG_INTERVAL = 500
)

var (
	errSkipWarmStartAnalytics      = errors.New("skip warm start analytics")
	errWarmStartRemovedGreenBefore = errors.New("warm start removed (green before cohort)")
)

var (
	config       *commons.Config
	logger       *commons.Logger
	db           *commons.DB
	elastic      *commons.Elastic
	accountMap   map[uint]dmodels.Account
	siteMap      map[uint]dmodels.Site
	deviceMap    map[uint]dmodels.Device
	masterDataMu sync.RWMutex

	writeFailureMu sync.Mutex
	writeFailures  []writeFailure
)

type writeFailure struct {
	source      string
	operationID string
	warmStartID uint
}

func main() {
	execute()
}

func execute() {
	initialize()
	process()
}

var (
	startTime *string
	endTime   *string
	workers   *int
)

type processingCursor struct {
	WarmStartTime time.Time
	WarmStartID   uint
}

func initialize() {
	var err error

	configPath := flag.String("config_file", "", "Path of config file")
	logFilePath := flag.String("log_file", "", "Path of log file")
	logLevel := flag.String("log_level", "info", "Log level")
	startTime = flag.String("start_time", "", "Start time for processing (RFC3339 format, e.g., 2024-01-01T00:00:00Z). If not specified, uses last processed cursor from DB")
	endTime = flag.String("end_time", "", "End time for processing (RFC3339 format). Defaults to now")
	workers = flag.Int("workers", 5, "Concurrent warm start processors (1 = fully sequential)")

	flag.Parse()

	if *logFilePath == "" || *configPath == "" {
		log.Fatal("error: please provide required arguments")
		flag.Usage()
		os.Exit(1)
	}

	config, err = commons.GetConfig(*configPath)
	if err != nil {
		log.Fatalf("error initializing config: %v", err)
		panic(err)
	}

	llogLevel, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		log.Fatalf("error parsing log level: %v", err)
		panic(err)
	}

	logger = commons.GetLogger(*logFilePath, llogLevel)
	logger.Infof("warm-start-analytics starting (config=%s log=%s)", *configPath, *logFilePath)

	logger.Infof("connecting to olap postgres")
	db, err = commons.GetOLAPDB(config.DBConfig.Postgres)
	if err != nil {
		log.Fatalf("error initializing db: %v", err)
		panic(err)
	}
	logger.Infof("olap postgres connected")

	logger.Infof("connecting to elasticsearch")
	elastic, err = commons.GetElastic(config.ElasticConfig)
	if err != nil {
		log.Fatalf("error initializing elasticsearch: %v", err)
		panic(err)
	}
	logger.Infof("elasticsearch client ready")

	loadMasterData()
}

func loadMasterData() {
	var accounts []dmodels.Account
	accountMap = make(map[uint]dmodels.Account)
	if err := db.ORM.Find(&accounts).Error; err != nil {
		logger.Errorf("error fetching accounts: %v", err)
	} else {
		for _, account := range accounts {
			accountMap[account.ID] = account
		}
		logger.Infof("loaded %d accounts", len(accountMap))
	}

	var sites []dmodels.Site
	siteMap = make(map[uint]dmodels.Site)
	if err := db.ORM.Find(&sites).Error; err != nil {
		logger.Errorf("error fetching sites: %v", err)
	} else {
		for _, site := range sites {
			siteMap[site.ID] = site
		}
		logger.Infof("loaded %d sites", len(siteMap))
	}

	var devices []dmodels.Device
	deviceMap = make(map[uint]dmodels.Device)
	if err := db.ORM.Where("deleted_at IS NULL").Find(&devices).Error; err != nil {
		logger.Errorf("error fetching devices: %v", err)
	} else {
		for _, device := range devices {
			deviceMap[device.ID] = device
		}
		logger.Infof("loaded %d devices (including inactive)", len(deviceMap))
	}
}

func process() {
	cursor := determineIncrementalCursor()
	if cursor.WarmStartTime.IsZero() {
		return
	}
	endTimeValue := determineEndTime()
	if endTimeValue.IsZero() {
		return
	}
	if !endTimeValue.After(cursor.WarmStartTime) {
		logger.Infof("nothing to process: end (%s) is not after cursor (%s)",
			endTimeValue.Format(time.RFC3339), cursor.WarmStartTime.Format(time.RFC3339))
		return
	}

	logger.Infof("processing warm starts from cursor (%s warm_start_id=%d) to %s",
		cursor.WarmStartTime.Format(time.RFC3339), cursor.WarmStartID, endTimeValue.Format(time.RFC3339))

	writeFailureMu.Lock()
	writeFailures = writeFailures[:0]
	writeFailureMu.Unlock()

	warmStarts, err := fetchWarmStarts(cursor, endTimeValue)
	if err != nil {
		logger.Errorf("error fetching warm starts: %v", err)
		return
	}

	if len(warmStarts) == 0 {
		logger.Info("no warm starts found in the specified time range")
		return
	}

	processedCount, purgedCount, removedGreenCount, errorCount := processWarmStarts(warmStarts)

	logger.Infof("processing complete: %d indexed, %d purged analytics (ES+PG by operation_id), %d warm starts removed (green before), %d errors",
		processedCount, purgedCount, removedGreenCount, errorCount)
	logger.Infof("time range: cursor (%s id=%d) to %s",
		cursor.WarmStartTime.Format(time.RFC3339), cursor.WarmStartID, endTimeValue.Format(time.RFC3339))

	writeFailureMu.Lock()
	fails := append([]writeFailure(nil), writeFailures...)
	writeFailureMu.Unlock()
	if len(fails) > 0 {
		logger.Warnf("write failures during run: count=%d", len(fails))
		for _, f := range fails {
			if f.operationID != "" {
				logger.Warnf("  source=%s operation_id=%s warm_start_id=%d", f.source, f.operationID, f.warmStartID)
			} else {
				logger.Warnf("  source=%s warm_start_id=%d", f.source, f.warmStartID)
			}
		}
	}
}

func determineIncrementalCursor() processingCursor {
	if *startTime != "" {
		return processingCursor{WarmStartTime: parseStartTime()}
	}

	lastProcessed := getLastProcessedCursor()
	if lastProcessed.WarmStartTime.IsZero() {
		logger.Errorf("no checkpoint found in device_warm_start_analytics; provide --start_time for the initial run")
		return processingCursor{}
	}
	now := time.Now()
	timeSinceCheckpoint := now.Sub(lastProcessed.WarmStartTime)
	logger.Infof("processing since checkpoint (%s warm_start_id=%d, %.1f minutes ago)",
		lastProcessed.WarmStartTime.Format(time.RFC3339), lastProcessed.WarmStartID, timeSinceCheckpoint.Minutes())
	return lastProcessed
}

func parseStartTime() time.Time {
	cutoffTime, err := time.Parse(time.RFC3339, *startTime)
	if err != nil {
		logger.Fatalf("error parsing start_time: %v. Use RFC3339 format (e.g., 2024-01-01T00:00:00Z)", err)
		return time.Time{}
	}
	return cutoffTime
}

func determineEndTime() time.Time {
	if *endTime == "" {
		if *startTime == "" {
			return time.Now().Add(-time.Duration(OBSERVATION_WINDOW_MINUTES) * time.Minute)
		}
		return time.Now()
	}

	endTimeValue, err := time.Parse(time.RFC3339, *endTime)
	if err != nil {
		logger.Fatalf("error parsing end_time: %v. Use RFC3339 format (e.g., 2024-01-01T00:00:00Z)", err)
		return time.Time{}
	}
	return endTimeValue
}

func fetchWarmStarts(cursor processingCursor, endTimeValue time.Time) ([]dmodels.DeviceWarmStart, error) {
	var warmStarts []dmodels.DeviceWarmStart
	logger.Infof("extracting warm starts in range: (%s, id>%d) to %s",
		cursor.WarmStartTime.Format(time.RFC3339), cursor.WarmStartID, endTimeValue.Format(time.RFC3339))
	q := db.ORM.Where("created_at <= ? AND is_active = ?", endTimeValue, true)
	if cursor.WarmStartID > 0 {
		q = q.Where("(created_at > ?) OR (created_at = ? AND id > ?)",
			cursor.WarmStartTime, cursor.WarmStartTime, cursor.WarmStartID)
	} else {
		q = q.Where("created_at >= ?", cursor.WarmStartTime)
	}
	err := q.
		Order("created_at ASC, id ASC").
		Find(&warmStarts).Error

	if err != nil {
		return nil, err
	}

	logger.Infof("found %d active warm starts to process", len(warmStarts))
	return warmStarts, nil
}

func processWarmStarts(warmStarts []dmodels.DeviceWarmStart) (processedCount, purgedCount, removedGreenCount, errorCount int) {
	n := len(warmStarts)
	t0 := time.Now()
	w := *workers
	if w < 1 {
		w = 1
	}
	logger.Infof("processing %d warm starts (workers=%d, progress every %d)", n, w, WARM_START_PROGRESS_LOG_INTERVAL)

	if w == 1 {
		var pc, purgc, rgc, ec int
		for i := range warmStarts {
			warmStart := warmStarts[i]
			err := processWarmStart(warmStart)
			if err != nil {
				if errors.Is(err, errSkipWarmStartAnalytics) {
					purgc++
				} else if errors.Is(err, errWarmStartRemovedGreenBefore) {
					rgc++
				} else {
					logger.Errorf("error processing warm start %d: %v", warmStart.ID, err)
					ec++
				}
			} else {
				pc++
			}
			done := i + 1
			if done%WARM_START_PROGRESS_LOG_INTERVAL == 0 || done == n {
				elapsed := time.Since(t0).Round(time.Second)
				secs := time.Since(t0).Seconds()
				rate := 0.0
				if secs > 0 {
					rate = float64(done) / secs
				}
				logger.Infof("progress %d/%d indexed=%d purged=%d removed_green=%d errors=%d elapsed=%s (~%.0f/s)",
					done, n, pc, purgc, rgc, ec, elapsed, rate)
			}
		}
		return pc, purgc, rgc, ec
	}

	var pc, purgc, rgc, ec, done int64
	var g errgroup.Group
	g.SetLimit(w)
	for i := range warmStarts {
		ws := warmStarts[i]
		g.Go(func() error {
			err := processWarmStart(ws)
			if err != nil {
				if errors.Is(err, errSkipWarmStartAnalytics) {
					atomic.AddInt64(&purgc, 1)
				} else if errors.Is(err, errWarmStartRemovedGreenBefore) {
					atomic.AddInt64(&rgc, 1)
				} else {
					logger.Errorf("error processing warm start %d: %v", ws.ID, err)
					atomic.AddInt64(&ec, 1)
				}
			} else {
				atomic.AddInt64(&pc, 1)
			}
			d := atomic.AddInt64(&done, 1)
			if d%int64(WARM_START_PROGRESS_LOG_INTERVAL) == 0 || d == int64(n) {
				elapsed := time.Since(t0).Round(time.Second)
				secs := time.Since(t0).Seconds()
				rate := 0.0
				if secs > 0 {
					rate = float64(d) / secs
				}
				logger.Infof("progress %d/%d indexed=%d purged=%d removed_green=%d errors=%d elapsed=%s (~%.0f/s)",
					d, n, atomic.LoadInt64(&pc), atomic.LoadInt64(&purgc), atomic.LoadInt64(&rgc), atomic.LoadInt64(&ec), elapsed, rate)
			}
			return nil
		})
	}
	_ = g.Wait()
	return int(atomic.LoadInt64(&pc)), int(atomic.LoadInt64(&purgc)), int(atomic.LoadInt64(&rgc)), int(atomic.LoadInt64(&ec))
}

func getOrLoadDevice(deviceID uint) (dmodels.Device, error) {
	masterDataMu.RLock()
	d, ok := deviceMap[deviceID]
	masterDataMu.RUnlock()
	if ok {
		return d, nil
	}
	masterDataMu.Lock()
	defer masterDataMu.Unlock()
	if d, ok = deviceMap[deviceID]; ok {
		return d, nil
	}
	var dbDevice dmodels.Device
	if err := db.ORM.Where("id = ?", deviceID).First(&dbDevice).Error; err != nil {
		return dmodels.Device{}, fmt.Errorf("device %d not found in database", deviceID)
	}
	deviceMap[deviceID] = dbDevice
	return dbDevice, nil
}

func getOrLoadSite(siteID uint) (dmodels.Site, error) {
	masterDataMu.RLock()
	s, ok := siteMap[siteID]
	masterDataMu.RUnlock()
	if ok {
		return s, nil
	}
	masterDataMu.Lock()
	defer masterDataMu.Unlock()
	if s, ok = siteMap[siteID]; ok {
		return s, nil
	}
	var dbSite dmodels.Site
	if err := db.ORM.Where("id = ?", siteID).First(&dbSite).Error; err != nil {
		return dmodels.Site{}, fmt.Errorf("site %d not found in database", siteID)
	}
	siteMap[siteID] = dbSite
	return dbSite, nil
}

func getOrLoadAccount(accountID uint) (dmodels.Account, bool) {
	if accountID == 0 {
		return dmodels.Account{}, false
	}
	masterDataMu.RLock()
	a, ok := accountMap[accountID]
	masterDataMu.RUnlock()
	if ok {
		return a, true
	}
	masterDataMu.Lock()
	defer masterDataMu.Unlock()
	if a, ok = accountMap[accountID]; ok {
		return a, true
	}
	var acc dmodels.Account
	if err := db.ORM.First(&acc, accountID).Error; err != nil {
		return dmodels.Account{}, false
	}
	accountMap[accountID] = acc
	return acc, true
}

func processWarmStart(warmStart dmodels.DeviceWarmStart) error {
	device, err := getOrLoadDevice(warmStart.DeviceID)
	if err != nil {
		return err
	}

	site, err := getOrLoadSite(warmStart.SiteID)
	if err != nil {
		return err
	}

	account, accountExists := getOrLoadAccount(site.AccountID)

	statusBefore := getDeviceStatusBefore(warmStart)
	if statusBefore == nil {
		logger.Debugf("warm start %d: missing pre-state — purging analytics by operation_id", warmStart.ID)
		removeWarmStartAnalyticsFromStores(warmStart.OperationID, warmStart.ID)
		return errSkipWarmStartAnalytics
	}
	beforeCategory := getStatusCategory(statusBefore.Status)
	if beforeCategory == STATUS_CATEGORY_GREEN {
		logger.Debugf("warm start %d: before category green — removing analytics + marking warm start inactive", warmStart.ID)
		return deactivateGreenBeforeWarmStart(warmStart)
	}
	if beforeCategory != STATUS_CATEGORY_RED {
		logger.Debugf("warm start %d: excluded (before category %s, red-before cohort) — purging analytics by operation_id", warmStart.ID, beforeCategory)
		removeWarmStartAnalyticsFromStores(warmStart.OperationID, warmStart.ID)
		return errSkipWarmStartAnalytics
	}

	afterRows := getDeviceStatusesInObservationWindow(warmStart.DeviceID, warmStart.CreatedAt)
	if len(afterRows) == 0 {
		logger.Debugf("warm start %d: missing post-state in %dm window — purging analytics by operation_id", warmStart.ID, OBSERVATION_WINDOW_MINUTES)
		removeWarmStartAnalyticsFromStores(warmStart.OperationID, warmStart.ID)
		return errSkipWarmStartAnalytics
	}

	outcome, isSuccessful, firstGreen, lastAfter, bounceFirstBad := evaluateWarmStartOutcome(afterRows)
	statusAfter := lastAfter

	gatewayDevice := findGatewayDeviceForWarmStart(device)
	failedComponents := extractFailedComponents(statusBefore)

	doc := buildEffectivenessDocument(warmStart, device, site, account, accountExists, statusBefore, statusAfter, outcome, isSuccessful, firstGreen, gatewayDevice, failedComponents, bounceFirstBad)
	return indexDocument(doc, warmStart.ID)
}

func getDeviceStatusBefore(warmStart dmodels.DeviceWarmStart) *dmodels.DeviceStatus {
	var status dmodels.DeviceStatus
	var err error
	if warmStart.StatusID > 0 {
		err = db.ORM.
			Where("id = ? AND device_id = ?", warmStart.StatusID, warmStart.DeviceID).
			First(&status).Error
	} else {
		err = db.ORM.
			Where("device_id = ? AND updated_at < ?", warmStart.DeviceID, warmStart.CreatedAt).
			Order("updated_at DESC, created_at DESC").
			First(&status).Error
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		logger.Errorf("error fetching status before warm start for warm_start_id=%d device %d: %v", warmStart.ID, warmStart.DeviceID, err)
		return nil
	}

	return &status
}

func getDeviceStatusesInObservationWindow(deviceID uint, warmStartTime time.Time) []dmodels.DeviceStatus {
	windowEnd := warmStartTime.Add(time.Duration(OBSERVATION_WINDOW_MINUTES) * time.Minute)
	var rows []dmodels.DeviceStatus
	err := db.ORM.
		Where("device_id = ? AND updated_at >= ? AND created_at <= ?",
			deviceID, warmStartTime, windowEnd).
		Order("created_at ASC, updated_at ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		logger.Errorf("error fetching statuses in observation window for device %d: %v", deviceID, err)
		return nil
	}
	return rows
}

func evaluateWarmStartOutcome(afterRows []dmodels.DeviceStatus) (outcome string, isSuccessful bool, firstGreen, lastAfter *dmodels.DeviceStatus, bounceFirstBadCategory string) {
	if len(afterRows) == 0 {
		return "", false, nil, nil, ""
	}
	last := &afterRows[len(afterRows)-1]
	firstGreenIdx := -1
	for i := range afterRows {
		if getStatusCategory(afterRows[i].Status) == STATUS_CATEGORY_GREEN {
			firstGreenIdx = i
			break
		}
	}
	if firstGreenIdx < 0 {
		return OutcomeFailed, false, nil, last, ""
	}
	fg := &afterRows[firstGreenIdx]
	for j := firstGreenIdx + 1; j < len(afterRows); j++ {
		cat := getStatusCategory(afterRows[j].Status)
		if cat == STATUS_CATEGORY_RED || cat == STATUS_CATEGORY_YELLOW {
			return OutcomeBounced, false, fg, last, cat
		}
	}
	return OutcomeTrueSuccess, true, fg, last, ""
}

func getStatusCategory(status string) string {
	statusLower := strings.ToLower(strings.TrimSpace(status))

	if statusLower == STATUS_CATEGORY_RED || statusLower == "red" {
		return STATUS_CATEGORY_RED
	}
	if statusLower == STATUS_CATEGORY_YELLOW || statusLower == "yellow" {
		return STATUS_CATEGORY_YELLOW
	}
	if statusLower == STATUS_CATEGORY_GREEN || statusLower == "green" {
		return STATUS_CATEGORY_GREEN
	}

	if strings.Contains(statusLower, "red") || strings.Contains(statusLower, "error") ||
		strings.Contains(statusLower, "down") || strings.Contains(statusLower, "in-error") {
		return STATUS_CATEGORY_RED
	}
	if strings.Contains(statusLower, "yellow") || strings.Contains(statusLower, "warning") ||
		strings.Contains(statusLower, "in-warning") {
		return STATUS_CATEGORY_YELLOW
	}
	if strings.Contains(statusLower, "green") || strings.Contains(statusLower, "good") ||
		strings.Contains(statusLower, "idle") || strings.Contains(statusLower, "in-use") {
		return STATUS_CATEGORY_GREEN
	}

	return STATUS_CATEGORY_YELLOW
}

func statusDisplayFromDeviceStatus(ds *dmodels.DeviceStatus) string {
	if ds == nil {
		return ""
	}
	if len(ds.AdditionalInfo) == 0 {
		return ds.Status
	}
	var meta struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(ds.AdditionalInfo, &meta); err != nil || strings.TrimSpace(meta.Status) == "" {
		return ds.Status
	}
	return strings.TrimSpace(meta.Status)
}

func findGatewayDeviceForWarmStart(device dmodels.Device) *dmodels.Device {
	if isGatewayDeviceType(device.DeviceTypeCode) {
		return &device
	}

	if device.ParentDeviceID > 0 {
		parentDevice, err := getOrLoadDevice(device.ParentDeviceID)
		if err == nil && isGatewayDeviceType(parentDevice.DeviceTypeCode) {
			p := parentDevice
			return &p
		}
	}

	siteDevices, err := getSiteGatewayDevices(device.SiteID)
	if err != nil || len(siteDevices) == 0 {
		return nil
	}

	if device.LocalID != 0 {
		for _, siteDevice := range siteDevices {
			if siteDevice.LocalID == device.LocalID || siteDevice.DeviceTypeCode == DEVICE_TYPE_SSOM {
				return &siteDevice
			}
		}
	}

	return &siteDevices[0]
}

func isGatewayDeviceType(deviceTypeCode string) bool {
	return deviceTypeCode == DEVICE_TYPE_SSOM || deviceTypeCode == DEVICE_TYPE_OMNIA
}

func getSiteGatewayDevices(siteID uint) ([]dmodels.Device, error) {
	var siteDevices []dmodels.Device
	err := db.ORM.
		Where("site_id = ? AND device_type_code IN ? AND deleted_at IS NULL",
			siteID, []string{DEVICE_TYPE_SSOM, DEVICE_TYPE_OMNIA}).
		Find(&siteDevices).Error
	return siteDevices, err
}

func extractFailedComponents(status *dmodels.DeviceStatus) []FailedComponent {
	if status == nil || len(status.AdditionalInfo) == 0 {
		return nil
	}

	var deviceData amodels.Device
	if err := json.Unmarshal(status.AdditionalInfo, &deviceData); err != nil {
		return nil
	}

	var failedComponents []FailedComponent
	for componentName, component := range deviceData.Components {
		if isComponentBadStatus(component.Status) {
			failedComponents = append(failedComponents, FailedComponent{
				ComponentName:   componentName,
				ComponentStatus: component.Status,
				ComponentCause:  component.Cause,
				CloudTimestamp:  string(component.CloudTimestamp),
				DeviceTimestamp: string(component.DeviceTimestamp),
			})
		}
	}

	return failedComponents
}

func isComponentBadStatus(status string) bool {
	statusLower := strings.ToLower(strings.TrimSpace(status))
	badStatuses := []string{"in-error", "in-warning", "down"}
	for _, badStatus := range badStatuses {
		if statusLower == strings.ToLower(badStatus) {
			return true
		}
	}
	return false
}

type WarmStartEffectivenessDocument struct {
	Timestamp        time.Time            `json:"timestamp"`
	Account          AccountInfo          `json:"account"`
	Site             SiteInfo             `json:"site"`
	DeviceInError    DeviceInfo           `json:"device_in_error"`
	GatewayDevice    DeviceInfo           `json:"gateway_device"`
	FailedComponents []FailedComponent    `json:"failed_components"`
	WarmStart        WarmStartInfo        `json:"warm_start"`
	StatusBefore     StatusInfo           `json:"status_before"`
	StatusAfter      StatusInfo           `json:"status_after"`
	Effectiveness    EffectivenessMetrics `json:"effectiveness"`
	Metadata         MetadataInfo         `json:"metadata"`
}

type FailedComponent struct {
	ComponentName   string `json:"component_name"`
	ComponentStatus string `json:"component_status"`
	ComponentCause  string `json:"component_cause,omitempty"`
	CloudTimestamp  string `json:"cloud_timestamp,omitempty"`
	DeviceTimestamp string `json:"device_timestamp,omitempty"`
}

type AccountInfo struct {
	AccountID     uint   `json:"account_id"`
	AccountName   string `json:"account_name"`
	AccountEmails string `json:"account_emails,omitempty"`
	SiteGroupID   uint   `json:"site_group_id,omitempty"`
	VorexID       int    `json:"vorex_id,omitempty"`
}

type SiteInfo struct {
	SiteID      uint   `json:"site_id"`
	SiteName    string `json:"site_name"`
	StoreNumber string `json:"store_number,omitempty"`
	Brand       string `json:"brand,omitempty"`
	City        string `json:"city,omitempty"`
	State       string `json:"state,omitempty"`
	Country     string `json:"country,omitempty"`
}

type DeviceInfo struct {
	DeviceID       uint   `json:"device_id"`
	LocalID        int    `json:"local_id"`
	DeviceTypeCode string `json:"device_type_code"`
	DeviceModel    string `json:"device_model,omitempty"`
	SerialNumber   string `json:"serial_number,omitempty"`
}

type WarmStartInfo struct {
	WarmStartID   uint      `json:"warm_start_id"`
	OperationID   string    `json:"operation_id,omitempty"`
	AttemptNumber int       `json:"attempt_number"`
	WarmStartTime time.Time `json:"warm_start_time"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

type StatusInfo struct {
	Status     string    `json:"status,omitempty"`
	Category   string    `json:"category,omitempty"`
	StatusTime time.Time `json:"status_time,omitempty"`
	HasStatus  bool      `json:"has_status"`
}

type EffectivenessMetrics struct {
	OutcomeVerdict        string   `json:"outcome_verdict"`
	IsSuccessful          bool     `json:"is_successful"`
	StatusBefore          string   `json:"status_before"`
	StatusAfter           string   `json:"status_after"`
	StatusChange          string   `json:"status_change"`
	TimeToRecoveryMinutes *float64 `json:"time_to_recovery_minutes,omitempty"`
}

type MetadataInfo struct {
	ProcessedAt   time.Time `json:"processed_at"`
	ScriptVersion string    `json:"script_version"`
}

func buildEffectivenessDocument(
	warmStart dmodels.DeviceWarmStart,
	device dmodels.Device,
	site dmodels.Site,
	account dmodels.Account,
	accountExists bool,
	statusBefore, statusAfter *dmodels.DeviceStatus,
	outcome string,
	isSuccessful bool,
	firstGreen *dmodels.DeviceStatus,
	gatewayDevice *dmodels.Device,
	failedComponents []FailedComponent,
	bounceFirstBadCategory string,
) WarmStartEffectivenessDocument {

	now := time.Now()

	accountInfo := AccountInfo{}
	if accountExists {
		accountInfo = AccountInfo{
			AccountID:     account.ID,
			AccountName:   account.Name,
			AccountEmails: account.Emails,
			SiteGroupID:   account.SiteGroupId,
			VorexID:       account.VorexId,
		}
	}

	siteInfo := SiteInfo{
		SiteID:      site.ID,
		SiteName:    site.SiteName,
		StoreNumber: site.StoreNumber,
		Brand:       site.Brand,
		City:        site.City,
		Country:     site.Country,
	}

	deviceInErrorInfo := DeviceInfo{
		DeviceID:       device.ID,
		LocalID:        device.LocalID,
		DeviceTypeCode: device.DeviceTypeCode,
		DeviceModel:    device.DeviceModel,
		SerialNumber:   device.SerialNumber,
	}

	gatewayDeviceInfo := DeviceInfo{}
	if gatewayDevice != nil {
		gatewayDeviceInfo = DeviceInfo{
			DeviceID:       gatewayDevice.ID,
			LocalID:        gatewayDevice.LocalID,
			DeviceTypeCode: gatewayDevice.DeviceTypeCode,
			DeviceModel:    gatewayDevice.DeviceModel,
			SerialNumber:   gatewayDevice.SerialNumber,
		}
	}

	warmStartInfo := WarmStartInfo{
		WarmStartID:   warmStart.ID,
		OperationID:   warmStart.OperationID,
		AttemptNumber: warmStart.AttemptNumber,
		WarmStartTime: warmStart.CreatedAt,
		ErrorMessage:  warmStart.ErrorMessage,
	}

	statusBeforeInfo := StatusInfo{HasStatus: statusBefore != nil}
	if statusBefore != nil {
		statusBeforeInfo.Status = statusDisplayFromDeviceStatus(statusBefore)
		statusBeforeInfo.Category = getStatusCategory(statusBefore.Status)
		statusBeforeInfo.StatusTime = statusBefore.UpdatedAt
	}

	statusAfterInfo := StatusInfo{HasStatus: statusAfter != nil}
	if statusAfter != nil {
		statusAfterInfo.Status = statusDisplayFromDeviceStatus(statusAfter)
		statusAfterInfo.Category = getStatusCategory(statusAfter.Status)
		statusAfterInfo.StatusTime = statusAfter.UpdatedAt
	}

	statusChange := effectivenessStatusChange(outcome, statusBeforeInfo, statusAfterInfo, bounceFirstBadCategory)
	var timeToRecovery *float64
	if firstGreen != nil && (outcome == OutcomeTrueSuccess || outcome == OutcomeBounced) {
		recoveryTime := firstGreen.UpdatedAt.Sub(warmStart.CreatedAt).Minutes()
		timeToRecovery = &recoveryTime
	}

	effectiveness := EffectivenessMetrics{
		OutcomeVerdict:        outcome,
		IsSuccessful:          isSuccessful,
		StatusBefore:          statusBeforeInfo.Category,
		StatusAfter:           statusAfterInfo.Category,
		StatusChange:          statusChange,
		TimeToRecoveryMinutes: timeToRecovery,
	}

	metadata := MetadataInfo{
		ProcessedAt:   now,
		ScriptVersion: "1.2.0",
	}

	return WarmStartEffectivenessDocument{
		Timestamp:        warmStart.CreatedAt,
		Account:          accountInfo,
		Site:             siteInfo,
		DeviceInError:    deviceInErrorInfo,
		GatewayDevice:    gatewayDeviceInfo,
		FailedComponents: failedComponents,
		WarmStart:        warmStartInfo,
		StatusBefore:     statusBeforeInfo,
		StatusAfter:      statusAfterInfo,
		Effectiveness:    effectiveness,
		Metadata:         metadata,
	}
}

func determineStatusChange(statusBefore, statusAfter StatusInfo) string {
	if !statusBefore.HasStatus {
		return "unknown_to_" + statusAfter.Category
	}
	if !statusAfter.HasStatus {
		return statusBefore.Category + "_to_unknown"
	}

	if statusBefore.Category == statusAfter.Category {
		return "no_change"
	}

	return statusBefore.Category + "_to_" + statusAfter.Category
}

func effectivenessStatusChange(outcome string, statusBefore, statusAfter StatusInfo, bounceFirstBadCategory string) string {
	if outcome == OutcomeBounced && bounceFirstBadCategory != "" {
		b := statusBefore.Category
		if b == "" {
			b = "unknown"
		}
		return b + "_to_green_then_" + bounceFirstBadCategory
	}
	return determineStatusChange(statusBefore, statusAfter)
}

func getLastProcessedCursor() processingCursor {
	var row struct {
		WarmStartTime *time.Time `gorm:"column:warm_start_time"`
		WarmStartID   *uint      `gorm:"column:warm_start_id"`
	}
	if err := db.ORM.Raw(`SELECT warm_start_time, warm_start_id
		FROM device_warm_start_analytics
		ORDER BY warm_start_time DESC, warm_start_id DESC
		LIMIT 1`).Scan(&row).Error; err == nil && row.WarmStartTime != nil && row.WarmStartID != nil {
		return processingCursor{
			WarmStartTime: *row.WarmStartTime,
			WarmStartID:   *row.WarmStartID,
		}
	}
	return processingCursor{}
}

func analyticsDocumentID(warmStartID uint) string {
	return fmt.Sprintf("warm-start-%d", warmStartID)
}

func removeWarmStartAnalyticsFromStores(operationID string, warmStartID uint) {
	op := strings.TrimSpace(operationID)
	if op != "" {
		if err := db.ORM.Exec(
			`DELETE FROM device_warm_start_analytics WHERE warm_start_id IN (SELECT id FROM device_warm_starts WHERE operation_id = ?)`,
			op,
		).Error; err != nil {
			logger.Warnf("Postgres delete device_warm_start_analytics by operation_id=%s: %v", op, err)
		}
		elasticDeleteByWarmStartOperationID(op)
		return
	}
	if warmStartID == 0 {
		return
	}
	if err := db.ORM.Exec(`DELETE FROM device_warm_start_analytics WHERE warm_start_id = ?`, warmStartID).Error; err != nil {
		logger.Warnf("Postgres delete device_warm_start_analytics warm_start_id=%d: %v", warmStartID, err)
	}
	elasticDeleteByWarmStartIDFallback(warmStartID)
}

func deactivateGreenBeforeWarmStart(ws dmodels.DeviceWarmStart) error {
	removeWarmStartAnalyticsFromStores(ws.OperationID, ws.ID)
	op := strings.TrimSpace(ws.OperationID)
	if op != "" {
		if err := db.ORM.Exec(`UPDATE device_warm_starts SET is_active = false, updated_at = NOW() WHERE operation_id = ?`, op).Error; err != nil {
			return fmt.Errorf("deactivate device_warm_starts operation_id=%s: %w", op, err)
		}
	} else {
		logger.Warnf("warm start %d: empty operation_id; deactivating device_warm_starts by id", ws.ID)
		if err := db.ORM.Exec(`UPDATE device_warm_starts SET is_active = false, updated_at = NOW() WHERE id = ?`, ws.ID).Error; err != nil {
			return fmt.Errorf("deactivate device_warm_starts id=%d: %w", ws.ID, err)
		}
	}
	return errWarmStartRemovedGreenBefore
}

func recordWriteFailure(source, operationID string, warmStartID uint) {
	writeFailureMu.Lock()
	defer writeFailureMu.Unlock()
	writeFailures = append(writeFailures, writeFailure{
		source:      source,
		operationID: strings.TrimSpace(operationID),
		warmStartID: warmStartID,
	})
}

func elasticDeleteByWarmStartOperationID(operationID string) {
	if elastic == nil || elastic.Client == nil || strings.TrimSpace(operationID) == "" {
		return
	}
	dbqBody, err := json.Marshal(map[string]interface{}{
		"conflicts": "proceed",
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"warm_start.operation_id": operationID,
			},
		},
	})
	if err != nil {
		logger.Warnf("Elasticsearch delete-by-query marshal operation_id: %v", err)
		return
	}
	req := esapi.DeleteByQueryRequest{
		Index: []string{WARM_START_ANALYTICS_INDEX},
		Body:  bytes.NewReader(dbqBody),
	}
	res, err := req.Do(elastic.Context, elastic.Client)
	if err != nil {
		logger.Warnf("Elasticsearch delete-by-query warm_start.operation_id=%s: %v", operationID, err)
		return
	}
	defer res.Body.Close()
	if res.IsError() {
		logger.Warnf("Elasticsearch delete-by-query warm_start.operation_id=%s: %s", operationID, res.String())
	}
}

func elasticDeleteByWarmStartIDFallback(warmStartID uint) {
	if warmStartID == 0 || elastic == nil || elastic.Client == nil {
		return
	}
	docID := analyticsDocumentID(warmStartID)
	req := esapi.DeleteRequest{
		Index:      WARM_START_ANALYTICS_INDEX,
		DocumentID: docID,
	}
	res, err := req.Do(elastic.Context, elastic.Client)
	if err != nil {
		logger.Warnf("Elasticsearch delete %s: %v", docID, err)
	} else {
		defer res.Body.Close()
		if res.IsError() && res.StatusCode != 404 {
			logger.Warnf("Elasticsearch delete %s: %s", docID, res.String())
		}
	}
	dbqBody, err := json.Marshal(map[string]interface{}{
		"conflicts": "proceed",
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"warm_start.warm_start_id": warmStartID,
			},
		},
	})
	if err != nil {
		logger.Warnf("Elasticsearch delete-by-query marshal warm_start_id=%d: %v", warmStartID, err)
		return
	}
	dbq := esapi.DeleteByQueryRequest{
		Index: []string{WARM_START_ANALYTICS_INDEX},
		Body:  bytes.NewReader(dbqBody),
	}
	res2, err2 := dbq.Do(elastic.Context, elastic.Client)
	if err2 != nil {
		logger.Warnf("Elasticsearch delete-by-query warm_start.warm_start_id=%d: %v", warmStartID, err2)
		return
	}
	defer res2.Body.Close()
	if res2.IsError() {
		logger.Warnf("Elasticsearch delete-by-query warm_start.warm_start_id=%d: %s", warmStartID, res2.String())
	}
}

func indexDocument(doc WarmStartEffectivenessDocument, warmStartID uint) error {
	docBytes, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("error marshaling document: %w", err)
	}

	docID := analyticsDocumentID(warmStartID)

	req := esapi.IndexRequest{
		Index:      WARM_START_ANALYTICS_INDEX,
		DocumentID: docID,
		Body:       bytes.NewReader(docBytes),
	}

	res, err := req.Do(elastic.Context, elastic.Client)
	if err != nil {
		recordWriteFailure("elasticsearch", doc.WarmStart.OperationID, warmStartID)
		return fmt.Errorf("error indexing document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		recordWriteFailure("elasticsearch", doc.WarmStart.OperationID, warmStartID)
		return fmt.Errorf("error response from Elasticsearch: %s", res.String())
	}

	logger.Debugf("Successfully indexed warm start %d to Elasticsearch", warmStartID)

	if err := upsertAnalyticsPG(doc); err != nil {
		logger.Errorf("Failed to upsert warm start %d to PG: %v", warmStartID, err)
		recordWriteFailure("postgres", doc.WarmStart.OperationID, warmStartID)
		return fmt.Errorf("postgres upsert after elasticsearch index warm_start_id=%d: %w", warmStartID, err)
	}

	return nil
}

func upsertAnalyticsPG(doc WarmStartEffectivenessDocument) error {
	fcBytes, err := json.Marshal(doc.FailedComponents)
	if err != nil {
		return fmt.Errorf("error marshaling failed_components: %w", err)
	}

	var gatewayDeviceID *uint
	if doc.GatewayDevice.DeviceID > 0 {
		gatewayDeviceID = &doc.GatewayDevice.DeviceID
	}

	var statusBeforeTime, statusAfterTime *time.Time
	if doc.StatusBefore.HasStatus {
		statusBeforeTime = &doc.StatusBefore.StatusTime
	}
	if doc.StatusAfter.HasStatus {
		statusAfterTime = &doc.StatusAfter.StatusTime
	}

	return db.ORM.Exec(`INSERT INTO device_warm_start_analytics
		(warm_start_id, warm_start_time, site_id, device_id, gateway_device_id,
		 status_before, status_before_category, status_before_time,
		 status_after, status_after_category, status_after_time,
		 is_successful, status_change, time_to_recovery_minutes,
		 failed_components, outcome_verdict)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (warm_start_id) DO UPDATE SET
			warm_start_time = EXCLUDED.warm_start_time,
			site_id = EXCLUDED.site_id,
			device_id = EXCLUDED.device_id,
			gateway_device_id = EXCLUDED.gateway_device_id,
			status_before = EXCLUDED.status_before,
			status_before_category = EXCLUDED.status_before_category,
			status_before_time = EXCLUDED.status_before_time,
			status_after = EXCLUDED.status_after,
			status_after_category = EXCLUDED.status_after_category,
			status_after_time = EXCLUDED.status_after_time,
			is_successful = EXCLUDED.is_successful,
			status_change = EXCLUDED.status_change,
			time_to_recovery_minutes = EXCLUDED.time_to_recovery_minutes,
			failed_components = EXCLUDED.failed_components,
			outcome_verdict = EXCLUDED.outcome_verdict,
			updated_at = NOW()`,
		doc.WarmStart.WarmStartID,
		doc.WarmStart.WarmStartTime,
		doc.Site.SiteID,
		doc.DeviceInError.DeviceID,
		gatewayDeviceID,
		doc.StatusBefore.Status,
		doc.StatusBefore.Category,
		statusBeforeTime,
		doc.StatusAfter.Status,
		doc.StatusAfter.Category,
		statusAfterTime,
		doc.Effectiveness.IsSuccessful,
		doc.Effectiveness.StatusChange,
		doc.Effectiveness.TimeToRecoveryMinutes,
		string(fcBytes),
		doc.Effectiveness.OutcomeVerdict,
	).Error
}
