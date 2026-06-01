package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	amodels "jfsentrytech/models/api"
	dmodels "jfsentrytech/models/db"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	STATUS_ERROR   = "in-error"
	STATUS_WARNING = "in-warning"
	STATUS_DOWN    = "down"
	STATUS_UNKNOWN = "unknown"
	STATUS_GOOD    = "idle"
	STATUS_IN_USE  = "in-use"

	COMPONENT_STATUS_ERROR   = "in-error"
	COMPONENT_STATUS_WARNING = "in-warning"
	COMPONENT_STATUS_DOWN    = "down"
	COMPONENT_STATUS_GOOD    = "idle"
	COMPONENT_STATUS_IN_USE  = "in-use"

	DEVICE_TYPE_SSOM  = "SSOM"
	DEVICE_TYPE_OMNIA = "OMNIA"

	RETRY_INTERVAL_MINUTES = 15
	COOLDOWN_HOURS         = 24
	MAX_ATTEMPTS           = 2

	API_RETRY_COUNT    = 0
	API_RETRY_INTERVAL = 10

	WARM_START_ASAP = "ASAP"
	WARM_START_NITE = "NITE"

	STATUS_CATEGORY_RED = "red"
)

var (
	componentStatusBad = []string{COMPONENT_STATUS_ERROR, COMPONENT_STATUS_WARNING, COMPONENT_STATUS_DOWN}

	warmStartNever = []string{
		"printer",
		"cloud",
		"serial interface",
		"mediamanager-a",
		"mediamanager-b",
		"app_icsplayer",
		"dcc",
		"ipump",
		"mph",
	}

	// Components that trigger ASAP warm starts
	warmStartASAP = []string{
		"system",
		"cardreader",
		"pumpproxy",
		"crindproxy",
		"twowire",
		"pinpad",
		"display",
	}

	// Components that trigger NITE warm starts
	warmStartNITE = []string{
		"platform",
		"mediasyncclient",
	}
)

var (
	config        *commons.Config
	logger        *commons.Logger
	db            *commons.DB
	i360Api       *commons.I360API
	siteMap       map[uint]dmodels.Site
	deviceMap     map[uint]dmodels.Device
	entityConfigs commons.EntityConfigurations
)

func main() {
	execute()
}

func execute() {
	initialize()
	for {
		logger.Info("Starting device warm start monitoring cycle")
		process()
		logger.Info("Completed device warm start monitoring cycle")
		time.Sleep(1 * time.Minute)
	}
}

func initialize() {
	var err error

	configPath := flag.String("config_file", "", "Path of config file")
	logFilePath := flag.String("log_file", "", "Path of log file")
	logLevel := flag.String("log_level", "info", "Log level")

	flag.Parse()

	if *logFilePath == "" || *configPath == "" {
		log.Fatal("Error: Please Provide Required Arguments")
		flag.Usage()
		os.Exit(1)
	}

	config, err = commons.GetConfig(*configPath)
	if err != nil {
		log.Fatalf("Error Initializing Config: %v", err)
		panic(err)
	}

	llogLevel, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		log.Fatalf("Error Parsing Log Level: %v", err)
		panic(err)
	}

	logger = commons.GetLogger(*logFilePath, llogLevel)

	db, err = commons.GetOLAPDB(config.DBConfig.Postgres)
	if err != nil {
		log.Fatalf("Error Initializing DB: %v", err)
		panic(err)
	}

	entityConfigs = commons.NewDBEntityConfigurations(db)

	var sites []dmodels.Site
	siteMap = make(map[uint]dmodels.Site)
	if err := db.ORM.Find(&sites).Error; err != nil {
		logger.Errorf("error fetching sites: %v", err)
		return
	}
	for _, site := range sites {
		siteMap[site.ID] = site
	}

	var devices []dmodels.Device
	deviceMap = make(map[uint]dmodels.Device)
	if err := db.ORM.Where("is_active = ? AND deleted_at IS NULL", true).Find(&devices).Error; err != nil {
		logger.Errorf("error fetching devices: %v", err)
		return
	}
	for _, device := range devices {
		deviceMap[device.ID] = device
	}
}

func process() {
	if sleepDuration := getQuietHoursSleepDuration(); sleepDuration > 0 {
		logger.Infof("Currently in quiet hours (11 PM - 5 AM EST). Sleeping for %v until 5 AM EST", sleepDuration)
		time.Sleep(sleepDuration)
		logger.Info("Quiet hours ended, resuming warm start processing")
	}

	i360Api = commons.GetI360API(config, logger)
	if i360Api == nil {
		logger.Error("Failed to initialize I360API")
		return
	}

	var deviceStatusMap = make(map[uint]dmodels.DeviceStatus)

	var deviceIDs []uint
	err := db.ORM.Model(&dmodels.DeviceStatus{}).
		Where("status = ? AND is_active = ?", STATUS_CATEGORY_RED, true).
		Distinct("device_id").
		Pluck("device_id", &deviceIDs).Error

	if err != nil {
		logger.Errorf("error fetching device IDs: %v", err)
		return
	}

	for _, deviceID := range deviceIDs {
		var latestStatus dmodels.DeviceStatus
		err := db.ORM.
			Where("device_id = ? AND is_active = ?", deviceID, true).
			Order("updated_at DESC").
			Preload("Device").
			First(&latestStatus).Error

		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Errorf("error fetching latest status for device %d: %v", deviceID, err)
			}
			continue
		}

		if latestStatus.Status != STATUS_CATEGORY_RED {
			continue
		}

		deviceStatusMap[deviceID] = latestStatus
	}

	logger.Infof("found %d devices with red status", len(deviceStatusMap))

	processed, skipped, warmStarted, errored := 0, 0, 0, 0
	for deviceID, status := range deviceStatusMap {
		processed++
		device := getDeviceIfExists(deviceID)
		if device == nil {
			skipped++
			logger.Debugf("Device %d skipped: device doesn't exist in db", deviceID)
			continue
		}

		if strings.Contains(device.DeviceModel, "FlexPay") {
			skipped++
			logger.Debugf("Device %d skipped: FlexPay device", deviceID)
			continue
		}

		processDevice(device, status, &warmStarted, &errored)
	}
	logger.Infof("warm start cycle: processed=%d skipped=%d warmStarted=%d errored=%d", processed, skipped, warmStarted, errored)
}

func processDevice(device *dmodels.Device, status dmodels.DeviceStatus, warmStarted *int, errored *int) {
	logger.Debugf("Processing device %d with status %s", device.ID, status.Status)

	site, siteExists := siteMap[device.SiteID]
	if !siteExists {
		logger.Debugf("Device %d skipped: site %d not found", device.ID, device.SiteID)
		return
	}

	allowed, err := commons.IsWarmStartAllowed(entityConfigs, device.SiteID, site.AccountID)
	if err != nil {
		logger.Errorf("error checking warm start configuration for device %d: %v", device.ID, err)
		*errored++
		return
	}
	if !allowed {
		logger.Debugf("Device %d skipped: warm start not allowed for site %d", device.ID, device.SiteID)
		return
	}

	hasEligibleComponents, warmStartType := checkEligibleComponents(status)
	if !hasEligibleComponents {
		return
	}

	logger.Infof("device %d: eligible for %s warm start", device.ID, warmStartType)

	shouldIssue, attemptNumber, err := shouldIssueWarmStart(device.ID)
	if err != nil {
		logger.Errorf("error checking warm start eligibility for device %d: %v", device.ID, err)
		*errored++
		return
	}

	if !shouldIssue {
		logger.Infof("device %d skipped: not eligible (timing/cooldown)", device.ID)
		return
	}

	gatewayDeviceID, gatewayDeviceType, err := findGatewayDevice(device)
	if err != nil {
		logger.Errorf("error finding gateway device for device %d: %v", device.ID, err)
		*errored++
		return
	}

	if gatewayDeviceID == "" {
		logger.Infof("device %d skipped: no gateway device found", device.ID)
		return
	}

	logger.Infof("device %d: issuing %s warm start via gateway %s (type: %s), attempt %d",
		device.ID, warmStartType, gatewayDeviceID, gatewayDeviceType, attemptNumber)

	operation, err := i360Api.SendWarmStartCommand(
		[]string{gatewayDeviceID},
		API_RETRY_COUNT,
		API_RETRY_INTERVAL,
	)

	if err != nil {
		logger.Errorf("error issuing warm start for device %d: %v", device.ID, err)
		logWarmStart(device, status, "", attemptNumber, nil, err.Error())
		*errored++
		return
	}

	var responseData json.RawMessage
	if operation != nil {
		responseData, _ = json.Marshal(operation)
	}

	logWarmStart(device, status, operation.OperationID, attemptNumber, responseData, "")
	*warmStarted++
	logger.Infof("device %d: warm started %s via gateway %s, operationId=%s, attempt %d",
		device.ID, warmStartType, gatewayDeviceID, operation.OperationID, attemptNumber)
}

func shouldIssueWarmStart(deviceID uint) (bool, int, error) {
	var warmStarts []dmodels.DeviceWarmStart
	err := db.ORM.
		Where("device_id = ? AND is_active = ?", deviceID, true).
		Order("created_at DESC").
		Find(&warmStarts).Error

	if err != nil {
		return false, 0, err
	}

	now := time.Now()
	cutoffTime := now.Add(-COOLDOWN_HOURS * time.Hour)

	var recentAttempts []dmodels.DeviceWarmStart
	err = db.ORM.
		Where("device_id = ? AND is_active = ? AND created_at >= ?", deviceID, true, cutoffTime).
		Order("created_at DESC").
		Find(&recentAttempts).Error

	if err != nil {
		return false, 0, err
	}

	if len(recentAttempts) >= MAX_ATTEMPTS {
		oldestRecentAttempt := recentAttempts[len(recentAttempts)-1]
		timeSinceOldest := now.Sub(oldestRecentAttempt.CreatedAt)

		if timeSinceOldest < COOLDOWN_HOURS*time.Hour {
			logger.Debugf("Device %d has reached max attempts (%d) within 24 hours, cooldown active", deviceID, MAX_ATTEMPTS)
			return false, 0, nil
		}
	}

	if len(warmStarts) == 0 {
		logger.Debugf("Device %d: No previous warm starts found, eligible for warm start", deviceID)
		return true, 1, nil
	}

	latestWarmStart := warmStarts[0]
	latestWarmStartTime := latestWarmStart.CreatedAt

	timeSinceLastWarmStart := now.Sub(latestWarmStartTime)
	if timeSinceLastWarmStart < RETRY_INTERVAL_MINUTES*time.Minute {
		logger.Debugf("Device %d: Not enough time passed since last warm start (%.1f minutes, need %d minutes)",
			deviceID, timeSinceLastWarmStart.Minutes(), RETRY_INTERVAL_MINUTES)
		return false, 0, nil
	}

	attemptNumber := len(recentAttempts) + 1
	logger.Debugf("Device %d: Eligible for warm start, attempt number %d (last warm start was %.1f minutes ago)",
		deviceID, attemptNumber, timeSinceLastWarmStart.Minutes())
	return true, attemptNumber, nil
}

func findGatewayDevice(device *dmodels.Device) (string, string, error) {
	if isGatewayDeviceType(device.DeviceTypeCode) {
		return strconv.Itoa(int(device.ID)), device.DeviceTypeCode, nil
	}
	if gatewayID, gatewayType := findParentGateway(device); gatewayID != "" {
		return gatewayID, gatewayType, nil
	}
	return findSiteGateway(device)
}

func isGatewayDeviceType(deviceTypeCode string) bool {
	return deviceTypeCode == DEVICE_TYPE_SSOM || deviceTypeCode == DEVICE_TYPE_OMNIA
}

func findParentGateway(device *dmodels.Device) (string, string) {
	if device.ParentDeviceID == 0 {
		return "", ""
	}
	parentDevice := getDeviceIfExists(device.ParentDeviceID)
	if parentDevice != nil && isGatewayDeviceType(parentDevice.DeviceTypeCode) {
		return strconv.Itoa(int(parentDevice.ID)), parentDevice.DeviceTypeCode
	}
	return "", ""
}

func findSiteGateway(device *dmodels.Device) (string, string, error) {
	siteDevices, err := getSiteGatewayDevices(device.SiteID)
	if err != nil {
		return "", "", err
	}
	if len(siteDevices) == 0 {
		return "", "", nil
	}
	if device.LocalID != 0 {
		if gatewayID, gatewayType := findGatewayByLocalID(siteDevices, device.LocalID); gatewayID != "" {
			return gatewayID, gatewayType, nil
		}
	}
	return strconv.Itoa(int(siteDevices[0].ID)), siteDevices[0].DeviceTypeCode, nil
}

func getSiteGatewayDevices(siteID uint) ([]dmodels.Device, error) {
	var siteDevices []dmodels.Device
	err := db.ORM.
		Where("site_id = ? AND device_type_code IN ? AND is_active = ? AND deleted_at IS NULL",
			siteID, []string{DEVICE_TYPE_SSOM, DEVICE_TYPE_OMNIA}, true).
		Find(&siteDevices).Error
	return siteDevices, err
}

func findGatewayByLocalID(siteDevices []dmodels.Device, localID int) (string, string) {
	for _, siteDevice := range siteDevices {
		if siteDevice.LocalID == localID || siteDevice.DeviceTypeCode == DEVICE_TYPE_SSOM {
			return strconv.Itoa(int(siteDevice.ID)), siteDevice.DeviceTypeCode
		}
	}
	return "", ""
}

func checkEligibleComponents(status dmodels.DeviceStatus) (bool, string) {
	deviceData, ok := parseDeviceData(status)
	if !ok {
		return false, ""
	}
	if len(deviceData.Components) == 0 {
		return false, ""
	}
	warmStartType, hasEligibleComponent, badComponents := processComponents(deviceData.Components, status.DeviceID)
	if hasEligibleComponent && warmStartType == "" {
		warmStartType = WARM_START_ASAP
	}
	if !hasEligibleComponent && len(badComponents) > 0 {
		componentList := make([]string, 0, len(badComponents))
		for compName, compStatus := range badComponents {
			componentList = append(componentList, fmt.Sprintf("%s:%s", compName, compStatus))
		}
		logger.Debugf("Device %d skipped: no eligible components in bad state (bad components: %s)", status.DeviceID, strings.Join(componentList, ", "))
	}
	return hasEligibleComponent, warmStartType
}

func parseDeviceData(status dmodels.DeviceStatus) (amodels.Device, bool) {
	if len(status.AdditionalInfo) == 0 {
		return amodels.Device{}, false
	}
	var deviceData amodels.Device
	if err := json.Unmarshal(status.AdditionalInfo, &deviceData); err != nil {
		return amodels.Device{}, false
	}
	return deviceData, true
}

func processComponents(components map[string]amodels.Component, deviceID uint) (string, bool, map[string]string) {
	warmStartType := ""
	hasEligibleComponent := false
	badComponents := make(map[string]string)
	for componentName, component := range components {
		if !isComponentBadStatus(component.Status) {
			continue
		}
		badComponents[componentName] = component.Status
		logger.Debugf("Device %d component %s has bad status: %s", deviceID, componentName, component.Status)
		if shouldSkipComponent(componentName, component.Status) {
			continue
		}
		hasEligibleComponent = true
		warmStartType = determineWarmStartType(componentName, warmStartType)
	}
	return warmStartType, hasEligibleComponent, badComponents
}

func isComponentBadStatus(status string) bool {
	componentStatus := strings.ToLower(strings.TrimSpace(status))
	for _, badStatus := range componentStatusBad {
		if componentStatus == strings.ToLower(badStatus) {
			return true
		}
	}
	return false
}

func shouldSkipComponent(componentName, componentStatus string) bool {
	componentNameLower := strings.ToLower(strings.TrimSpace(componentName))
	if isComponentInList(componentNameLower, warmStartNever) {
		logger.Debugf("Warm start of component %s - ignored (never)", componentName)
		return true
	}
	if componentNameLower == "cardreader" && strings.EqualFold(strings.TrimSpace(componentStatus), COMPONENT_STATUS_WARNING) {
		logger.Debugf("Warm start cardreader in-warning - ignored")
		return true
	}
	return false
}

func determineWarmStartType(componentName string, currentType string) string {
	componentNameLower := strings.ToLower(strings.TrimSpace(componentName))
	if isComponentInList(componentNameLower, warmStartASAP) {
		if currentType != WARM_START_ASAP {
			logger.Debugf("Component %s triggers ASAP warm start", componentName)
			return WARM_START_ASAP
		}
		return currentType
	}
	if isComponentInList(componentNameLower, warmStartNITE) {
		if currentType == "" {
			logger.Debugf("Component %s triggers NITE warm start", componentName)
			return WARM_START_NITE
		}
		return currentType
	}
	if currentType == "" {
		logger.Debugf("Component %s in bad state triggers default warm start", componentName)
		return WARM_START_ASAP
	}
	return currentType
}

func isComponentInList(componentName string, list []string) bool {
	componentNameLower := strings.ToLower(strings.TrimSpace(componentName))
	for _, item := range list {
		if strings.ToLower(strings.TrimSpace(item)) == componentNameLower {
			return true
		}
	}
	return false
}

func logWarmStart(device *dmodels.Device, status dmodels.DeviceStatus, operationID string, attemptNumber int, responseData json.RawMessage, errorMsg string) {
	warmStart := dmodels.DeviceWarmStart{
		DeviceID:      device.ID,
		StatusID:      status.ID,
		LocalID:       device.LocalID,
		SiteID:        device.SiteID,
		Status:        status.Status,
		OperationID:   operationID,
		AttemptNumber: attemptNumber,
		ResponseData:  responseData,
		ErrorMessage:  errorMsg,
		IsActive:      true,
	}

	if err := db.ORM.Create(&warmStart).Error; err != nil {
		logger.Errorf("error logging warm start for device %d: %v", device.ID, err)
	} else {
		logger.Debugf("Logged warm start attempt for device %d, attempt %d, operation ID: %s, error: %s", device.ID, attemptNumber, operationID, errorMsg)
	}
}

func getQuietHoursSleepDuration() time.Duration {
	est, err := time.LoadLocation("America/New_York")
	if err != nil {
		logger.Errorf("error loading EST timezone: %v", err)
		return 0
	}
	now := time.Now().In(est)
	hour := now.Hour()

	if hour >= 23 || hour < 5 {
		today := time.Date(now.Year(), now.Month(), now.Day(), 5, 0, 0, 0, est)
		if hour >= 23 {
			today = today.Add(24 * time.Hour)
		}
		duration := today.Sub(now)
		return duration
	}
	return 0
}

func getDeviceIfExists(deviceID uint) *dmodels.Device {
	if device, exists := deviceMap[deviceID]; exists {
		return &device
	}

	var device dmodels.Device
	err := db.ORM.First(&device, deviceID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		logger.Errorf("DB error while checking device: %v", err)
		return nil
	}

	deviceMap[deviceID] = device
	return &device
}
