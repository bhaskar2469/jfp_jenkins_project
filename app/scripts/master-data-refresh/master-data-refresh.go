package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	amodels "jfsentrytech/models/api"
	dmodels "jfsentrytech/models/db"
	"jfsentrytech/shared"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const SOFTWARE_VERSION_INDEX = "software_versions"

var config *commons.Config
var logger *commons.Logger
var db *commons.DB
var elastic *commons.Elastic
var i360Api *commons.I360API
var vorex *commons.Vorex
var dataSource *string
var noOfWorkers int

func main() {
	execute()
}

func execute() {
	initialize()
	process()
}

func initialize() {
	var err error

	configPath := flag.String("config_file", "", "Path of config file")

	logFilePath := flag.String("log_file", "", "Path of log file")

	logLevel := flag.String("log_level", "info", "Log level")

	dataSource = flag.String("data_source", "insite_360", "Data Source (insite_360 or vorex)")

	noOfWorkers = *flag.Int("workers", 20, "Number of Workers To Be Used")

	flag.Parse()

	if *logFilePath == "" || *configPath == "" {
		log.Fatal("Error: Please Provide Required Arguments")
		flag.Usage()
		os.Exit(1)
	}

	if *dataSource != "insite_360" && *dataSource != "vorex" {
		log.Fatal("Error: Invalid Data Source. Choose either 'insite_360' or 'vorex'.")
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

	elastic, err = commons.GetElastic(config.ElasticConfig)
	if err != nil {
		log.Fatalf("Error Initializing ElasticSearch: %v", err)
		panic(err)
	}
}

func process() {
	switch *dataSource {
	case "insite_360":
		i360Api = commons.GetI360API(config, logger)
		if i360Api != nil {
			fillDevicesWithInsite360Info()
		}

	case "vorex":
		vorex = commons.GetVorex(config, logger)

		fillAccountsWithVorexInfo()
	}
}

func fillDevicesWithInsite360Info() {
	start := time.Now()

	var accounts []dmodels.Account
	db.ORM.Find(&accounts)
	accountNames := make(map[uint]string)
	for _, a := range accounts {
		accountNames[a.ID] = a.Name
	}

	var sites []dmodels.Site
	db.ORM.Find(&sites)

	logger.Infof("insite360 refresh: starting — %d accounts, %d sites, %d workers", len(accounts), len(sites), noOfWorkers)

	var totalDevices, totalNewSV, totalIndexedSV, totalDeactivated, sitesProcessed int64

	var wg sync.WaitGroup
	workers := make(chan struct{}, noOfWorkers)
	totalSites := int64(len(sites))

	for _, site := range sites {
		workers <- struct{}{}
		wg.Add(1)
		go func(site dmodels.Site) {
			defer func() {
				<-workers
				wg.Done()
			}()
			devices, newSV, indexedSV, deactivated := fillSiteDevices(site, accountNames[site.AccountID])
			atomic.AddInt64(&totalDevices, int64(devices))
			atomic.AddInt64(&totalNewSV, int64(newSV))
			atomic.AddInt64(&totalIndexedSV, int64(indexedSV))
			atomic.AddInt64(&totalDeactivated, int64(deactivated))
			done := atomic.AddInt64(&sitesProcessed, 1)
			if done%50 == 0 || done == totalSites {
				logger.Infof("insite360 refresh: progress %d/%d sites, %d devices so far",
					done, totalSites, atomic.LoadInt64(&totalDevices))
			}
		}(site)
	}

	wg.Wait()

	logger.Infof("insite360 refresh: completed in %s — %d sites, %d devices, %d new software versions (%d indexed to ES), %d devices deactivated",
		time.Since(start).Round(time.Second), len(sites), totalDevices, totalNewSV, totalIndexedSV, totalDeactivated)
}

func fillSiteDevices(site dmodels.Site, accountName string) (deviceCount, newSVCount, indexedSVCount, deactivatedCount int) {
	aDeviceIDs := make(map[string]bool)

	if !site.IsActive {
		// deactivation disabled: skipping deactivateUnavailableDevices to avoid false deactivations during entitlement investigation
		/*deactivatedCount = deactivateUnavailableDevices(site.ID, aDeviceIDs)
		if deactivatedCount > 0 {
			logger.Infof("site %d (%s): inactive — deactivated %d devices", site.ID, site.SiteName, deactivatedCount)
		}*/
		return
	}

	offset := int64(0)
	for {
		devices, err := i360Api.GetSiteStateHistory(int64(site.ID), offset, 1000)
		if err != nil {
			logger.Errorf("site %d (%s): error fetching devices at offset %d: %v", site.ID, site.SiteName, offset, err)
			return
		}

		if len(devices) == 0 {
			break
		}

		for _, aDevice := range devices {
			aDeviceIDs[aDevice.DeviceID] = true
			if !strings.Contains(aDevice.DeviceModel, "FlexPay") {
				deviceCount++
				fillDevice(aDevice, site)
				newSV, indexedSV := fillSoftwareVersions(aDevice, site, accountName)
				newSVCount += newSV
				indexedSVCount += indexedSV
			}
		}

		if len(devices) < 1000 {
			break
		}

		offset += 1000
	}

	// deactivation disabled: skipping deactivateUnavailableDevices to avoid false deactivations during entitlement investigation
	// deactivatedCount = deactivateUnavailableDevices(site.ID, aDeviceIDs)

	logger.Infof("site %d (%s): %d devices, %d new software versions (%d indexed), %d deactivated",
		site.ID, site.SiteName, deviceCount, newSVCount, indexedSVCount, deactivatedCount)

	return
}

func fillDevice(aDevice amodels.Device, site dmodels.Site) {
	var dDevice dmodels.Device
	dDevice.ID = uint(shared.ParseInt(aDevice.DeviceID))
	dDevice.LocalID = shared.ParseInt(aDevice.LocalID)
	dDevice.ParentDeviceID = uint(shared.ParseInt(aDevice.ParentDeviceID))
	dDevice.ParentDeviceType = aDevice.ParentDeviceType
	dDevice.DeviceTypeCode = aDevice.DeviceType
	dDevice.DeviceBrand = aDevice.Brand
	dDevice.SiteID = uint(shared.ParseInt(aDevice.SiteID))
	dDevice.SerialNumber = aDevice.SerialNumber
	dDevice.DeviceModel = aDevice.DeviceModel
	dDevice.IPAddress = aDevice.IPAddress
	dDevice.IsActive = true

	var eDevice dmodels.Device

	result := db.ORM.First(&eDevice, dDevice.ID)
	if result.Error != nil {
		if err := db.ORM.Create(&dDevice).Error; err != nil {
			logger.Errorf("device %s: failed to create: %v", aDevice.DeviceID, err)
		}
	} else {
		dDevice.CreatedAt = eDevice.CreatedAt
		if err := db.ORM.Save(&dDevice).Error; err != nil {
			logger.Errorf("device %s: failed to update: %v", aDevice.DeviceID, err)
		}
	}
}

func fillSoftwareVersions(aDevice amodels.Device, site dmodels.Site, accountName string) (newCount, indexedCount int) {
	var esDocsToIndex []ESSoftwareVersion

	for name, version := range aDevice.Firmware {
		deviceID := uint(shared.ParseInt(aDevice.DeviceID))

		var storedSoftwareVersion dmodels.SoftwareVersion
		result := db.ORM.
			Where("device_id = ? AND name = ? AND LOWER(version) = LOWER(?)", deviceID, strings.ToLower(name), version).
			Order("created_at DESC").
			First(&storedSoftwareVersion)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			dsv := dmodels.SoftwareVersion{
				DeviceID: deviceID,
				Name:     strings.ToLower(name),
				Version:  version,
			}
			if err := db.ORM.Create(&dsv).Error; err != nil {
				errStr := err.Error()
				isDuplicate := strings.Contains(errStr, "duplicate key") ||
					strings.Contains(errStr, "UNIQUE constraint") ||
					strings.Contains(errStr, "uk_software_versions_device_name_version") ||
					strings.Contains(errStr, "software_versions_pkey") ||
					strings.Contains(errStr, "23505")

				if isDuplicate {
					continue
				}
				logger.Errorf("device %s: failed to save software version %s=%s: %v", aDevice.DeviceID, name, version, err)
				continue
			}

			newCount++
			hashInput := fmt.Sprintf("%d_%s_%s", deviceID, dsv.Name, dsv.Version)
			esDocsToIndex = append(esDocsToIndex, ESSoftwareVersion{
				AccountName:           accountName,
				SiteID:                site.ID,
				SiteName:              site.SiteName,
				DeviceID:              deviceID,
				DeviceTypeCode:        aDevice.DeviceType,
				DeviceDescription:     "",
				FuelPosition:          aDevice.LocalID,
				SoftwareName:          dsv.Name,
				SoftwareVersion:       normalizeVersion(dsv.Name, dsv.Version),
				Timestamp:             dsv.CreatedAt,
				DeviceSoftwareVersion: generateHashID(hashInput),
			})
		} else if result.Error != nil {
			logger.Errorf("device %s: failed to query software version %s: %v", aDevice.DeviceID, name, result.Error)
		}
	}

	if len(esDocsToIndex) > 0 {
		if err := indexSoftwareVersionsBatch(esDocsToIndex); err != nil {
			logger.Errorf("device %s: failed to index %d software versions to ES: %v", aDevice.DeviceID, len(esDocsToIndex), err)
		} else {
			indexedCount = len(esDocsToIndex)
		}
	}

	return
}

func fillAccountsWithVorexInfo() {
	start := time.Now()
	logger.Info("vorex refresh: starting")

	accounts, err := vorex.GetAccounts()
	if err != nil {
		logger.Errorf("vorex refresh: failed to fetch accounts: %v", err)
		return
	}

	total, matched := 0, 0
	for _, account := range *accounts {
		if account.AccountType == "Client" {
			total++
			var dAccount dmodels.Account
			result := db.ORM.First(&dAccount, "name = ?", account.AccountName)
			if result.Error == nil {
				dAccount.VorexId = account.Id
				if err := db.ORM.Save(&dAccount).Error; err != nil {
					logger.Errorf("vorex refresh: failed to update account %s: %v", account.AccountName, err)
				} else {
					matched++
				}
			}
		}
	}

	logger.Infof("vorex refresh: completed in %s — %d client accounts fetched, %d matched and updated",
		time.Since(start).Round(time.Second), total, matched)
}

func deactivateUnavailableDevices(siteID uint, activeDeviceIDs map[string]bool) int {
	var dbDevices []dmodels.Device
	db.ORM.Where("site_id = ?", siteID).Find(&dbDevices)

	count := 0
	for _, dbDev := range dbDevices {
		if !activeDeviceIDs[strconv.FormatInt(int64(dbDev.ID), 10)] {
			dbDev.IsActive = false
			db.ORM.Save(&dbDev)
			count++
		}
	}
	return count
}

type ESSoftwareVersion struct {
	AccountName           string    `json:"account_name"`
	SiteID                uint      `json:"site_id"`
	SiteName              string    `json:"site_name"`
	DeviceID              uint      `json:"device_id"`
	DeviceTypeCode        string    `json:"device_type_code"`
	DeviceDescription     string    `json:"device_description"`
	FuelPosition          string    `json:"fuel_position"`
	SoftwareName          string    `json:"software_name"`
	SoftwareVersion       string    `json:"software_version"`
	Timestamp             time.Time `json:"timestamp"`
	DeviceSoftwareVersion string    `json:"id"`
}

func generateHashID(deviceSoftwareVersion string) string {
	hash := sha256.Sum256([]byte(deviceSoftwareVersion))
	return hex.EncodeToString(hash[:])
}

var (
	group1Names = map[string]bool{
		"os release": true, "client2pinpadversion": true, "client3pinpadversion": true,
		"client4pinpadversion": true, "client5pinpadversion": true, "serverpinpadversion": true,
		"core-fwr[build]": true, "omnia-webui": true,
	}
	group2Names = map[string]bool{
		"boot": true, "cloud": true, "crindbios": true, "diagnostic": true,
		"displaymanager": true, "emv": true, "gilbarcop2pe": true, "opt": true,
		"os": true, "printerextender": true, "resources": true, "vfi": true,
	}
)

func normalizeVersion(name, version string) string {
	if group1Names[name] {
		return strings.SplitN(version, "-", 2)[0]
	}
	if group2Names[name] && strings.Contains(version, "-") {
		parts := strings.SplitN(version, "-", 2)
		return parts[1]
	}
	return version
}

func indexSoftwareVersionsBatch(batch []ESSoftwareVersion) error {
	var bulkBuilder strings.Builder

	for _, sv := range batch {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": SOFTWARE_VERSION_INDEX,
				"_id":    sv.DeviceSoftwareVersion,
			},
		}
		metaBytes, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		bulkBuilder.Write(metaBytes)
		bulkBuilder.WriteString("\n")

		doc, err := json.Marshal(sv)
		if err != nil {
			return err
		}
		bulkBuilder.Write(doc)
		bulkBuilder.WriteString("\n")
	}

	res, err := elastic.Client.Bulk(strings.NewReader(bulkBuilder.String()))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk indexing failed: %s", res.String())
	}

	return nil
}
