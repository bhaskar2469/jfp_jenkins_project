package main

import (
	"encoding/json"
	"errors"
	"flag"
	"jfsentrytech/commons"
	amodels "jfsentrytech/models/api"
	dmodels "jfsentrytech/models/db"
	"jfsentrytech/shared"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	ORG_ID                  = 8000103646
	STATUS_UPDATE_THRESHOLD = 10 * time.Minute
	STATUS_CATEGORY_GREEN   = "green"
	STATUS_CATEGORY_YELLOW  = "yellow"
	STATUS_CATEGORY_RED     = "red"
)

var (
	errorStatuses = []string{"in-error", "down", "in-warning", "unknown"}
)

var config *commons.Config
var logger *commons.Logger
var db *commons.DB
var i360Api *commons.I360API
var siteMap map[uint]dmodels.Site
var entityConfigs commons.EntityConfigurations

func main() {
	execute()
}

func execute() {
	initialize()
	for {
		logger.Debug("Starting device status monitoring cycle")
		process()
		logger.Debug("Completed device status monitoring cycle")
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
}

func process() {
	i360Api = commons.GetI360API(config, logger)
	if i360Api == nil {
		return
	}
	categoryCounts := processAllDevices()
	logger.Infof("Status summary - Green: %d, Yellow: %d, Red: %d", categoryCounts[STATUS_CATEGORY_GREEN], categoryCounts[STATUS_CATEGORY_YELLOW], categoryCounts[STATUS_CATEGORY_RED])
}

func processAllDevices() map[string]int {
	categoryCounts := map[string]int{
		STATUS_CATEGORY_GREEN:  0,
		STATUS_CATEGORY_YELLOW: 0,
		STATUS_CATEGORY_RED:    0,
	}
	const pageLimit int64 = 500
	offset := int64(0)
	page := 1
	totalDevices := 0
	reportedTotal := -1
	for {
		logger.Infof("fetching devices page %d (offset=%d, limit=%d)", page, offset, pageLimit)
		devices, total, err := i360Api.GetOrgStateHistory(ORG_ID, offset, pageLimit, `not(deviceModel co "FlexPay")`)
		if err != nil {
			logger.Errorf("error fetching devices: %v", err)
			return categoryCounts
		}
		if reportedTotal < 0 {
			reportedTotal = total
			logger.Infof("org devices metadata total reported: %d", total)
		}
		if len(devices) == 0 {
			logger.Infof("no more devices, total fetched: %d (metadata total: %d)", totalDevices, reportedTotal)
			break
		}
		totalDevices += len(devices)
		logger.Infof(
			"received %d devices (total so far: %d / metadata total: %d), processing batch",
			len(devices), totalDevices, total)
		processDeviceBatch(devices, categoryCounts)
		logger.Infof("batch %d processed - running counts G:%d Y:%d R:%d",
			page, categoryCounts[STATUS_CATEGORY_GREEN], categoryCounts[STATUS_CATEGORY_YELLOW], categoryCounts[STATUS_CATEGORY_RED])
		offset += int64(len(devices))
		if total > 0 && offset >= int64(total) {
			logger.Infof("reached metadata total at offset %d, stopping pagination", offset)
			break
		}
		page++
	}
	return categoryCounts
}

func processDeviceBatch(devices []amodels.Device, categoryCounts map[string]int) {
	seenSites := make(map[uint]bool)
	for _, aDevice := range devices {
		siteID := uint(shared.ParseInt(aDevice.SiteID))
		site, exists := siteMap[siteID]
		if exists {
			allowed, err := commons.IsMonitoringAllowed(entityConfigs, siteID, site.AccountID)
			if err != nil {
				logger.Errorf("error checking monitoring configuration for site %d: %v", siteID, err)
				continue
			}
			if !allowed {
				logger.Debugf("Site %d skipped: monitoring not allowed", siteID)
				continue
			}
			category := processDevice(aDevice, site)
			if category != "" {
				categoryCounts[category]++
			}
		} else {
			logMissingSite(aDevice, siteID, seenSites)
		}
	}
}

func logMissingSite(aDevice amodels.Device, siteID uint, seenSites map[uint]bool) {
	if !seenSites[siteID] {
		logger.Debugf("site doesn't exist for siteId: %s, siteName: %s", aDevice.SiteID, aDevice.SiteName)
		seenSites[siteID] = true
	}
}

func processDevice(aDevice amodels.Device, site dmodels.Site) string {
	if strings.Contains(aDevice.DeviceModel, "FlexPay") {
		return ""
	}
	logger.Debugf("processing device status for device %s for site %d for account %d", aDevice.DeviceID, site.ID, site.AccountID)
	deviceId := uint(shared.ParseInt(aDevice.DeviceID))
	device := getDeviceIfExists(deviceId)
	if device == nil {
		logger.Debugf("device %s doesn't exit in db, site %d for account %d", aDevice.DeviceID, site.ID, site.AccountID)
		return ""
	}
	category := getStatusCategory(aDevice.Status)
	latestStatus := getLatestDeviceStatus(deviceId)
	if latestStatus != nil && isStatusCategoryEqual(aDevice.Status, latestStatus.Status) {
		if isStatusOlderThanThreshold(latestStatus) {
			createDeviceStatus(aDevice, device, site)
		} else {
			updateDeviceStatus(latestStatus, aDevice, site)
		}
	} else {
		createDeviceStatus(aDevice, device, site)
	}
	return category
}

func isStatusOlderThanThreshold(status *dmodels.DeviceStatus) bool {
	return time.Since(status.UpdatedAt) > STATUS_UPDATE_THRESHOLD
}

func updateDeviceStatus(latestStatus *dmodels.DeviceStatus, aDevice amodels.Device, site dmodels.Site) {
	additionalInfo, err := json.Marshal(aDevice)
	if err != nil {
		logger.Errorf("error while marshelling: %v", err)
		return
	}
	statusCategory := getStatusCategory(aDevice.Status)
	updates := map[string]interface{}{
		"updated_at":      time.Now(),
		"additional_info": additionalInfo,
		"status":          statusCategory,
		"cause":           aDevice.Cause,
	}
	if err := db.ORM.Model(latestStatus).Updates(updates).Error; err != nil {
		logger.Errorf("error updating device status: %v", err)
	} else {
		logger.Debugf("updated device status for device %s (same category) for site %d for account %d", aDevice.DeviceID, site.ID, site.AccountID)
	}
}

func createDeviceStatus(aDevice amodels.Device, device *dmodels.Device, site dmodels.Site) {
	deviceId := uint(shared.ParseInt(aDevice.DeviceID))
	var dDeviceStatus dmodels.DeviceStatus
	dDeviceStatus.DeviceID = deviceId
	dDeviceStatus.LocalID = device.LocalID
	dDeviceStatus.SiteID = device.SiteID
	dDeviceStatus.Status = getStatusCategory(aDevice.Status)
	dDeviceStatus.Cause = aDevice.Cause
	additionalInfo, err := json.Marshal(aDevice)
	if err != nil {
		logger.Errorf("error while marshelling: %v", err)
	}
	dDeviceStatus.AdditionalInfo = additionalInfo
	if err := db.ORM.Create(&dDeviceStatus).Error; err != nil {
		logger.Errorf("error creating device status: %v", err)
	} else {
		logger.Debugf("added device status details for device %s for site %d for account %d", aDevice.DeviceID, site.ID, site.AccountID)
	}
}

func getDeviceIfExists(deviceID uint) *dmodels.Device {
	var device dmodels.Device
	err := db.ORM.First(&device, deviceID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		logger.Errorf("DB error while checking device: %v", err)
		return nil
	}
	return &device
}

func getLatestDeviceStatus(deviceID uint) *dmodels.DeviceStatus {
	var deviceStatus dmodels.DeviceStatus
	err := db.ORM.Where("device_id = ? AND is_active = ?", deviceID, true).
		Order("created_at DESC").
		First(&deviceStatus).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		logger.Errorf("DB error while fetching latest device status: %v", err)
		return nil
	}
	return &deviceStatus
}

func isStatusCategoryEqual(currentStatus, previousStatus string) bool {
	currentCategory := getStatusCategory(currentStatus)
	return currentCategory == previousStatus
}

func getStatusCategory(status string) string {
	if status == "in-maintenance" {
		return STATUS_CATEGORY_YELLOW
	}
	if slices.Contains(errorStatuses, status) {
		return STATUS_CATEGORY_RED
	}
	return STATUS_CATEGORY_GREEN
}
