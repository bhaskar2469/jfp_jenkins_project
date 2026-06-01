package main

import (
	"flag"
	"fmt"
	"jfsentrytech/commons"
	dmodels "jfsentrytech/models/db"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

var (
	config     *commons.Config
	logger     *commons.Logger
	db         *commons.DB
	ekosAPI    *commons.EKOSAPI
	zeroCounts map[string]int
)

var endpoints = map[string]func() ([]map[string]interface{}, int, error){
	"health_check":   func() ([]map[string]interface{}, int, error) { return ekosAPI.HealthCheck() },
	"atg_deliveries": func() ([]map[string]interface{}, int, error) { return ekosAPI.GetATGDeliveries() },
	//"bulk_fuel_deliveries": func() ([]map[string]interface{}, int, error) { return ekosAPI.GetBulkFuelDeliveries() },
	//"fuel_prices":          func() ([]map[string]interface{}, int, error) { return ekosAPI.GetFuelPrices() },
	"inventory_readings": func() ([]map[string]interface{}, int, error) { return ekosAPI.GetInventoryReadings() },
	//"transactions": func() ([]map[string]interface{}, int, error) { return ekosAPI.GetTransactions() },
	//"userinfo":             func() ([]map[string]interface{}, int, error) { return ekosAPI.GetUserInfo() },
}

func main() {
	initialize()
	execute()
}

func initialize() {
	var err error

	configFile := flag.String("config_file", "", "Path of config file")
	logFilePath := flag.String("log_file", "", "Path of log file")
	logLevel := flag.String("log_level", "info", "Log level")

	flag.Parse()

	if *logFilePath == "" || *configFile == "" {
		log.Fatal("Error: Please Provide Required Arguments")
		flag.Usage()
		os.Exit(1)
	}

	config, err = commons.GetConfig(*configFile)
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

	ekosAPI = commons.GetEKOSAPI(config, logger)

	zeroCounts = make(map[string]int)
	for key := range endpoints {
		zeroCounts[key] = 0
	}

	logger.Info("ATG Data Ingester initialized successfully")
}

func execute() {
	pollInterval, err := time.ParseDuration(config.EKOSConfig.PollInterval)
	if err != nil {
		logger.Fatalf("Error parsing poll interval: %v", err)
	}

	logger.Infof("Starting ATG data ingester with interval: %v", pollInterval)

	for {
		logger.Info("Starting ATG data ingestion cycle")
		process()
		logger.Infof("Completed ATG data ingestion cycle, waiting for %v", pollInterval)
		time.Sleep(pollInterval)
	}
}

func process() {
	if !checkHealthStatus() {
		logger.Error("Health check failed, skipping all other API calls")
		return
	}

	logger.Info("Health check passed, proceeding with data ingestion")

	for key, fetchFunc := range endpoints {
		if key == "health_check" {
			continue
		}

		maxEmptyAttempts, _ := strconv.Atoi(config.EKOSConfig.MaxEmptyAttempts)
		if zeroCounts[key] >= maxEmptyAttempts {
			logger.Warnf("Skipping endpoint %s (too many empty results: %d/%d)", key, zeroCounts[key], maxEmptyAttempts)
			continue
		}

		logger.Infof("Polling endpoint: %s", key)

		start := time.Now()
		records, statusCode, err := fetchFunc()
		duration := time.Since(start)

		logAPIPoll(key, statusCode, len(records), int(duration.Milliseconds()), err)

		if statusCode != 200 {
			switch statusCode {
			case 404:
				logger.Infof("API Endpoint: %s, Status Code: %d (no data available)", key, statusCode)
			case 403:
				logger.Infof("API Endpoint: %s, Status Code: %d (insufficient permissions)", key, statusCode)
			default:
				logger.Infof("API Endpoint: %s, Status Code: %d, Response Body: %s", key, statusCode, records)
			}
		}

		if err != nil {
			logger.Errorf("Failed to fetch data from %s: %v", key, err)
			continue
		}

		if len(records) > 0 {
			logger.Infof("Sample record from %s: %+v", key, records[0])
		} else {
			logger.Infof("No records returned for %s", key)
		}

		if len(records) == 0 {
			zeroCounts[key]++
			logger.Infof("No records returned for %s (%d/%d)", key, zeroCounts[key], maxEmptyAttempts)
			continue
		}

		zeroCounts[key] = 0

		if err := storeData(key, records); err != nil {
			logger.Errorf("Failed to store data for %s: %v", key, err)
		} else {
			logger.Infof("Successfully stored %d records for %s", len(records), key)
		}
	}
}

func checkHealthStatus() bool {
	logger.Info("Performing health check...")

	start := time.Now()
	records, statusCode, err := endpoints["health_check"]()
	duration := time.Since(start)
	logAPIPoll("health_check", statusCode, len(records), int(duration.Milliseconds()), err)
	return statusCode == 200
}

func storeData(endpoint string, records []map[string]interface{}) error {
	switch endpoint {
	case "atg_deliveries":
		return storeATGDeliveries(records)
	case "bulk_fuel_deliveries":
		return storeBulkFuelDeliveries(records)
	case "fuel_prices":
		return storeFuelPrices(records)
	case "inventory_readings":
		return storeInventoryReadings(records)
	case "transactions":
		return storeTransactions(records)
	case "userinfo":
		return storeUsers(records)
	default:
		logger.Warnf("Unknown endpoint type: %s", endpoint)
		return nil
	}
}

func logAPIPoll(endpoint string, statusCode, recordsCount, durationMs int, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}

	now := time.Now()
	pollingLog := dmodels.EKOSAPIPollingLog{
		Endpoint:       endpoint,
		StatusCode:     statusCode,
		RecordsFetched: recordsCount,
		PollDurationMs: durationMs,
		ErrorMessage:   errorMsg,
		PolledAt:       &now,
	}

	if err := db.ORM.Create(&pollingLog).Error; err != nil {
		logger.Errorf("Failed to log API polling: %v", err)
	}
}

const (
	errorEnsuringFuelSite = "Error ensuring fuel site exists: %v"
	errorEnsuringUser     = "Error ensuring user exists: %v"
	dateFormat            = "2006-01-02"
)

func storeATGDeliveries(records []map[string]interface{}) error {
	for _, record := range records {
		if err := ensureFuelSiteExists(record); err != nil {
			logger.Errorf(errorEnsuringFuelSite, err)
			continue
		}

		delivery := buildATGDelivery(record)

		if delivery.SiteID == "" || delivery.TankID == "" || delivery.DeliveryDate == nil ||
			delivery.StartedAt == nil {
			logger.Warnf("Skipping ATG delivery with missing required fields: site_id=%s, tank_id=%s, delivery_date=%v, started_at=%v, volume=%f",
				delivery.SiteID, delivery.TankID, delivery.DeliveryDate, delivery.StartedAt, delivery.VolumeDelivered)
			continue
		}

		if err := db.ORM.Create(&delivery).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
				logger.Debugf("Skipping duplicate ATG delivery: site_id=%s, tank_id=%s, tank_name=%s, date=%s, started_at=%s, volume=%f",
					delivery.SiteID, delivery.TankID, delivery.TankName, delivery.DeliveryDate.Format("2006-01-02"),
					delivery.StartedAt.Format("15:04:05"), delivery.VolumeDelivered)
				continue
			}
			logger.Errorf("Error storing ATG delivery: %v", err)
			return err
		}
	}
	return nil
}

func buildATGDelivery(record map[string]interface{}) dmodels.EKOSATGDelivery {
	delivery := dmodels.EKOSATGDelivery{}

	if site, ok := record["site"].(map[string]interface{}); ok {
		if siteID, ok := site["id"].(float64); ok {
			delivery.SiteID = fmt.Sprintf("%.0f", siteID)
		}
		if siteName, ok := site["name"].(string); ok {
			delivery.SiteName = siteName
		}
		if siteNumber, ok := site["number"].(string); ok {
			delivery.SiteNumber = siteNumber
		}
	}

	if tank, ok := record["tank"].(map[string]interface{}); ok {
		if tankID, ok := tank["id"].(float64); ok {
			delivery.TankID = fmt.Sprintf("%.0f", tankID)
			delivery.DeliveryID = fmt.Sprintf("atg_%.0f", tankID)
		}
		if tankName, ok := tank["name"].(string); ok {
			delivery.TankName = tankName
		}
		if tankNumber, ok := tank["number"].(string); ok {
			delivery.TankNumber = tankNumber
		}
		if tankStatus, ok := tank["status"].(string); ok {
			delivery.TankStatus = tankStatus
		}
		if tankCapacity, ok := tank["capacity"].(float64); ok {
			delivery.TankCapacity = int64(tankCapacity)
		}
	}

	if product, ok := record["product"].(map[string]interface{}); ok {
		if productID, ok := product["id"].(float64); ok {
			delivery.ProductID = int64(productID)
		}
		if productName, ok := product["name"].(string); ok {
			delivery.ProductName = productName
		}
	}

	if date, ok := record["date"].(string); ok {
		if t, err := time.Parse(dateFormat, date); err == nil {
			delivery.DeliveryDate = &t
		}
	}

	if startedAt, ok := record["started_at"].(string); ok {
		if t, err := time.Parse("2006-01-02 15:04:05", startedAt); err == nil {
			delivery.StartedAt = &t
		}
	}

	if endedAt, ok := record["ended_at"].(string); ok {
		if t, err := time.Parse("2006-01-02 15:04:05", endedAt); err == nil {
			delivery.EndedAt = &t
		}
	}

	if startingVolume, ok := record["starting_volume"].(float64); ok {
		delivery.StartingVolume = startingVolume
	}
	if startingTCVolume, ok := record["starting_tc_volume"].(float64); ok {
		delivery.StartingTCVolume = startingTCVolume
	}
	if startingWaterLevel, ok := record["starting_water_level"].(string); ok {
		if level, err := strconv.ParseFloat(startingWaterLevel, 64); err == nil {
			delivery.StartingWaterLevel = level
		}
	}
	if startingTemperature, ok := record["starting_temperature"].(string); ok {
		if temp, err := strconv.ParseFloat(startingTemperature, 64); err == nil {
			delivery.StartingTemperature = temp
		}
	}
	if startingHeight, ok := record["starting_height"].(string); ok {
		if height, err := strconv.ParseFloat(startingHeight, 64); err == nil {
			delivery.StartingHeight = height
		}
	}

	if endingWaterLevel, ok := record["ending_water_level"].(string); ok {
		if level, err := strconv.ParseFloat(endingWaterLevel, 64); err == nil {
			delivery.EndingWaterLevel = level
		}
	}
	if endingTemperature, ok := record["ending_temperature"].(string); ok {
		if temp, err := strconv.ParseFloat(endingTemperature, 64); err == nil {
			delivery.EndingTemperature = temp
		}
	}
	if endingHeight, ok := record["ending_height"].(string); ok {
		if height, err := strconv.ParseFloat(endingHeight, 64); err == nil {
			delivery.EndingHeight = height
		}
	}

	if deliveredVolume, ok := record["delivered_volume"].(float64); ok {
		delivery.VolumeDelivered = deliveredVolume
	} else if deliveredVolume, ok := record["delivered_volume"].(string); ok {
		if volume, err := strconv.ParseFloat(deliveredVolume, 64); err == nil {
			delivery.VolumeDelivered = volume
		}
	}
	if deliveredTCVolume, ok := record["delivered_tc_volume"].(float64); ok {
		delivery.DeliveredTCVolume = deliveredTCVolume
	}

	delivery.Unit = "gallons"
	delivery.Status = "delivered"

	return delivery
}

func storeBulkFuelDeliveries(records []map[string]interface{}) error {
	for _, record := range records {
		if err := ensureFuelSiteExists(record); err != nil {
			logger.Errorf(errorEnsuringFuelSite, err)
			continue
		}

		delivery := buildBulkFuelDelivery(record)

		if delivery.DeliveryID == "" || delivery.SiteID == "" || delivery.DeliveryDate == nil {
			logger.Warnf("Skipping bulk fuel delivery with missing required fields: delivery_id=%s, site_id=%s, delivery_date=%v",
				delivery.DeliveryID, delivery.SiteID, delivery.DeliveryDate)
			continue
		}

		if err := db.ORM.Where("delivery_id = ?", delivery.DeliveryID).FirstOrCreate(&delivery).Error; err != nil {
			logger.Errorf("Error storing bulk fuel delivery: %v", err)
			return err
		}
	}
	return nil
}

func buildBulkFuelDelivery(record map[string]interface{}) dmodels.EKOSBulkFuelDelivery {
	delivery := dmodels.EKOSBulkFuelDelivery{}

	if site, ok := record["site"].(map[string]interface{}); ok {
		if siteID, ok := site["id"].(float64); ok {
			delivery.SiteID = fmt.Sprintf("%.0f", siteID)
		}
	}

	if product, ok := record["product"].(map[string]interface{}); ok {
		if productName, ok := product["name"].(string); ok {
			delivery.FuelType = productName
		}
	}

	if tank, ok := record["tank"].(map[string]interface{}); ok {
		if tankID, ok := tank["id"].(float64); ok {
			delivery.DeliveryID = fmt.Sprintf("bulk_%.0f", tankID)
		}
	}

	if dispatchRequestDate, ok := record["dispatch_request_date"].(string); ok {
		if t, err := time.Parse(dateFormat, dispatchRequestDate); err == nil {
			delivery.DeliveryDate = &t
		}
	}

	if netGallons, ok := record["net_gallons"].(string); ok {
		if volume, err := strconv.ParseFloat(netGallons, 64); err == nil {
			delivery.VolumeDelivered = volume
		}
	}

	if supplier, ok := record["supplier"].(map[string]interface{}); ok {
		if supplierName, ok := supplier["name"].(string); ok {
			delivery.SupplierName = supplierName
		}
	}

	if poNumber, ok := record["po_number"].(string); ok {
		delivery.PurchaseOrder = poNumber
	}

	if price, ok := record["price"].(string); ok {
		if priceFloat, err := strconv.ParseFloat(price, 64); err == nil {
			delivery.CostPerGallon = priceFloat
		}
	}

	if estimatedTotal, ok := record["estimated_total"].(string); ok {
		if total, err := strconv.ParseFloat(estimatedTotal, 64); err == nil {
			delivery.TotalCost = total
		}
	}

	delivery.Unit = "gallons"
	delivery.Status = "delivered"

	return delivery
}

func storeFuelPrices(records []map[string]interface{}) error {
	for _, record := range records {
		if err := ensureFuelSiteExists(record); err != nil {
			logger.Errorf(errorEnsuringFuelSite, err)
			continue
		}

		price := buildFuelPrice(record)
		if err := db.ORM.Where("site_id = ? AND fuel_type = ? AND effective_date = ? AND price_type = ?",
			price.SiteID, price.FuelType, price.EffectiveDate, price.PriceType).FirstOrCreate(&price).Error; err != nil {
			logger.Errorf("Error storing fuel price: %v", err)
			return err
		}
	}
	return nil
}

func buildFuelPrice(record map[string]interface{}) dmodels.EKOSFuelPrice {
	price := dmodels.EKOSFuelPrice{}

	if site, ok := record["site"].(map[string]interface{}); ok {
		if siteID, ok := site["id"].(float64); ok {
			price.SiteID = fmt.Sprintf("%.0f", siteID)
		}
	}

	if product, ok := record["product"].(map[string]interface{}); ok {
		if productName, ok := product["name"].(string); ok {
			price.FuelType = productName
		}
	}

	if priceValue, ok := record["price"].(string); ok {
		if priceFloat, err := strconv.ParseFloat(priceValue, 64); err == nil {
			price.PricePerGallon = priceFloat
		}
	}

	if beginDate, ok := record["begin_date"].(string); ok {
		if t, err := time.Parse(dateFormat, beginDate); err == nil {
			price.EffectiveDate = &t
		}
	}

	price.PriceType = "retail"

	return price
}

func storeInventoryReadings(records []map[string]interface{}) error {
	for _, record := range records {
		if err := ensureFuelSiteExists(record); err != nil {
			logger.Errorf(errorEnsuringFuelSite, err)
			continue
		}

		reading := buildInventoryReading(record)

		if reading.ReadingID == 0 || reading.SiteID == "" || reading.ReadingDate == nil {
			logger.Warnf("Skipping inventory reading with missing required fields: reading_id=%d, site_id=%s, reading_date=%v",
				reading.ReadingID, reading.SiteID, reading.ReadingDate)
			continue
		}

		if err := db.ORM.Create(&reading).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
				logger.Debugf("Skipping duplicate inventory reading: reading_id=%d, site_id=%s, date=%s",
					reading.ReadingID, reading.SiteID, reading.ReadingDate.Format("2006-01-02 15:04:05"))
				continue
			}
			logger.Errorf("Error storing inventory reading: %v", err)
			return err
		}
	}
	return nil
}

func buildInventoryReading(record map[string]interface{}) dmodels.EKOSInventoryReading {
	reading := dmodels.EKOSInventoryReading{}

	if readingID, ok := record["reading_id"].(float64); ok {
		reading.ReadingID = int64(readingID)
	}

	if site, ok := record["site"].(map[string]interface{}); ok {
		if siteID, ok := site["id"].(float64); ok {
			reading.SiteID = fmt.Sprintf("%.0f", siteID)
		}
		if siteName, ok := site["name"].(string); ok {
			reading.SiteName = siteName
		}
		if siteNumber, ok := site["number"].(string); ok {
			reading.SiteNumber = siteNumber
		}
	}

	if tank, ok := record["tank"].(map[string]interface{}); ok {
		if tankID, ok := tank["id"].(float64); ok {
			reading.TankID = fmt.Sprintf("%.0f", tankID)
		}
		if tankName, ok := tank["name"].(string); ok {
			reading.TankName = tankName
		}
		if tankNumber, ok := tank["number"].(string); ok {
			reading.TankNumber = tankNumber
		}
		if tankStatus, ok := tank["status"].(string); ok {
			reading.TankStatus = tankStatus
		}
		if tankCapacity, ok := tank["capacity"].(float64); ok {
			reading.TankCapacity = int64(tankCapacity)
		}
	}

	if product, ok := record["product"].(map[string]interface{}); ok {
		if productID, ok := product["id"].(float64); ok {
			reading.ProductID = int64(productID)
		}
		if productName, ok := product["name"].(string); ok {
			reading.ProductName = productName
		}
	}

	if inventoryReading, ok := record["inventory_reading"].(string); ok {
		if volume, err := strconv.ParseFloat(inventoryReading, 64); err == nil {
			reading.VolumeReading = volume
		}
	}

	if inventoryTime, ok := record["inventory_time"].(string); ok {
		if t, err := time.Parse("2006-01-02 15:04:05", inventoryTime); err == nil {
			reading.ReadingDate = &t
		} else if t, err := time.Parse(time.RFC3339, inventoryTime); err == nil {
			reading.ReadingDate = &t
		} else if t, err := time.Parse("2006-01-02T15:04:05Z", inventoryTime); err == nil {
			reading.ReadingDate = &t
		}
	}

	if temperature, ok := record["temperature"].(string); ok {
		if temp, err := strconv.ParseFloat(temperature, 64); err == nil {
			reading.Temperature = temp
		}
	}

	if waterLevel, ok := record["water_level"].(string); ok {
		if level, err := strconv.ParseFloat(waterLevel, 64); err == nil {
			reading.WaterLevel = level
		}
	}

	if waterVolume, ok := record["water_volume"].(string); ok {
		if volume, err := strconv.ParseFloat(waterVolume, 64); err == nil {
			reading.WaterVolume = volume
		}
	}

	if readingSource, ok := record["reading_source"].(string); ok {
		reading.ReadingSource = readingSource
	}

	if previousReadingID, ok := record["previous_reading_id"].(float64); ok {
		reading.PreviousReadingID = int64(previousReadingID)
	}

	reading.Unit = "gallons"
	return reading
}

func storeTransactions(records []map[string]interface{}) error {
	for _, record := range records {
		if err := ensureFuelSiteExists(record); err != nil {
			logger.Errorf(errorEnsuringFuelSite, err)
			continue
		}

		if err := ensureUserExists(record); err != nil {
			logger.Errorf(errorEnsuringUser, err)
			continue
		}

		transaction := buildTransaction(record)

		if transaction.TransactionID == "" || transaction.TransactionDate == nil {
			logger.Warnf("Skipping transaction with missing required fields: transaction_id=%s, transaction_date=%v",
				transaction.TransactionID, transaction.TransactionDate)
			continue
		}

		if err := db.ORM.Where("transaction_id = ?", transaction.TransactionID).FirstOrCreate(&transaction).Error; err != nil {
			logger.Errorf("Error storing transaction: %v", err)
			return err
		}
	}
	return nil
}

func buildTransaction(record map[string]interface{}) dmodels.EKOSTransaction {
	transaction := dmodels.EKOSTransaction{}

	if transactionID, ok := record["transactionId"].(float64); ok {
		transaction.TransactionID = fmt.Sprintf("%.0f", transactionID)
	}

	if location, ok := record["location"].(map[string]interface{}); ok {
		if siteNumber, ok := location["customerSiteNumber"].(string); ok {
			transaction.SiteID = siteNumber
		}
	}

	if driverID, ok := record["driverId"].(string); ok {
		transaction.UserID = driverID
	}

	if network, ok := record["network"].(string); ok {
		transaction.TransactionType = network
	}

	if product, ok := record["product"].(map[string]interface{}); ok {
		if productName, ok := product["name"].(string); ok {
			transaction.FuelType = productName
		}
	}

	if volume, ok := record["volume"].(string); ok {
		if vol, err := strconv.ParseFloat(volume, 64); err == nil {
			transaction.Volume = vol
		}
	}

	if unitCost, ok := record["unitCost"].(string); ok {
		if cost, err := strconv.ParseFloat(unitCost, 64); err == nil {
			transaction.PricePerGallon = cost
		}
	}

	if netDollars, ok := record["netDollars"].(string); ok {
		if amount, err := strconv.ParseFloat(netDollars, 64); err == nil {
			transaction.TotalAmount = amount
		}
	}

	if transactionDate, ok := record["transactionDate"].(string); ok {
		if t, err := time.Parse(dateFormat, transactionDate); err == nil {
			transaction.TransactionDate = &t
		}
	}

	if network, ok := record["network"].(string); ok {
		transaction.PaymentMethod = network
	}

	if transactionID, ok := record["transactionId"].(float64); ok {
		transaction.ReferenceNumber = fmt.Sprintf("%.0f", transactionID)
	}

	transaction.Unit = "gallons"

	return transaction
}

func storeUsers(records []map[string]interface{}) error {
	for _, record := range records {
		user := buildUser(record)
		if err := db.ORM.Where("user_id = ?", user.UserID).FirstOrCreate(&user).Error; err != nil {
			logger.Errorf("Error storing user: %v", err)
			return err
		}
	}
	return nil
}

func buildUser(record map[string]interface{}) dmodels.EKOSUser {
	user := dmodels.EKOSUser{}

	if userID, ok := record["user_id"].(string); ok {
		user.UserID = userID
	} else if userID, ok := record["id"].(string); ok {
		user.UserID = userID
	} else {
		user.UserID = "ekos_user"
	}

	if username, ok := record["username"].(string); ok {
		user.Username = username
	} else if username, ok := record["name"].(string); ok {
		user.Username = username
	} else {
		user.Username = user.UserID
	}

	if email, ok := record["email"].(string); ok {
		user.Email = email
	}

	if firstName, ok := record["first_name"].(string); ok {
		user.FirstName = firstName
	} else if firstName, ok := record["firstName"].(string); ok {
		user.FirstName = firstName
	}

	if lastName, ok := record["last_name"].(string); ok {
		user.LastName = lastName
	} else if lastName, ok := record["lastName"].(string); ok {
		user.LastName = lastName
	}

	if role, ok := record["role"].(string); ok {
		user.Role = role
	} else {
		user.Role = "api_user"
	}

	return user
}

func ensureFuelSiteExists(record map[string]interface{}) error {
	var siteID string

	if site, ok := record["site"].(map[string]interface{}); ok {
		if id, ok := site["id"].(float64); ok {
			siteID = fmt.Sprintf("%.0f", id)
		}
	}

	if siteID == "" {
		return nil
	}

	var site dmodels.EKOSFuelSite
	result := db.ORM.Where("site_id = ?", siteID).First(&site)

	if result.Error != nil {
		site = buildFuelSite(siteID, record)
		if err := db.ORM.Create(&site).Error; err != nil {
			return fmt.Errorf("failed to create fuel site %s: %w", siteID, err)
		}
		logger.Infof("Created fuel site: %s", siteID)
	}

	return nil
}

func buildFuelSite(siteID string, record map[string]interface{}) dmodels.EKOSFuelSite {
	site := dmodels.EKOSFuelSite{
		SiteID: siteID,
	}

	if siteObj, ok := record["site"].(map[string]interface{}); ok {
		if siteName, ok := siteObj["name"].(string); ok {
			site.SiteName = siteName
		} else {
			site.SiteName = siteID
		}

		if siteNumber, ok := siteObj["number"].(string); ok {
			site.Address = siteNumber
		}
	} else {
		site.SiteName = siteID
	}

	return site
}

func ensureUserExists(record map[string]interface{}) error {
	var userID string

	if driverID, ok := record["driverId"].(string); ok {
		userID = driverID
	}

	if userID == "" {
		return nil
	}

	var user dmodels.EKOSUser
	result := db.ORM.Where("user_id = ?", userID).First(&user)

	if result.Error != nil {
		user = buildUserFromTransaction(userID, record)
		if err := db.ORM.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %w", userID, err)
		}
		logger.Infof("Created user: %s", userID)
	}

	return nil
}

func buildUserFromTransaction(userID string, record map[string]interface{}) dmodels.EKOSUser {
	user := dmodels.EKOSUser{
		UserID: userID,
	}

	if firstName, ok := record["firstName"].(string); ok {
		user.FirstName = firstName
	}
	if lastName, ok := record["lastName"].(string); ok {
		user.LastName = lastName
	}

	user.Username = userID
	user.Role = "driver"

	return user
}
