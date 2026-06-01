package main

import (
	"bufio"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

type CustomTime struct {
	time.Time
}

func (ct *CustomTime) UnmarshalJSON(data []byte) error {
	timeStr := strings.Trim(string(data), `"`)

	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05.000",
	}

	var err error
	for _, format := range formats {
		ct.Time, err = time.Parse(format, timeStr)
		if err == nil {
			if strings.HasSuffix(timeStr, "Z") {
				ct.Time = ct.Time.UTC()
			} else if ct.Time.Location() == time.Local {
				ct.Time = ct.Time.UTC()
			}
			return nil
		}
	}

	return fmt.Errorf("unable to parse time %s: %v", timeStr, err)
}

type FlexibleString string

func (fs *FlexibleString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*fs = FlexibleString(s)
		return nil
	}

	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*fs = FlexibleString(n.String())
		return nil
	}

	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	switch val := v.(type) {
	case string:
		*fs = FlexibleString(val)
	case float64:
		*fs = FlexibleString(strconv.FormatFloat(val, 'f', -1, 64))
	case int64:
		*fs = FlexibleString(strconv.FormatInt(val, 10))
	case bool:
		*fs = FlexibleString(strconv.FormatBool(val))
	case nil:
		*fs = FlexibleString("")
	default:
		*fs = FlexibleString(fmt.Sprintf("%v", val))
	}

	return nil
}

func (fs *FlexibleString) String() string {
	if fs == nil {
		return ""
	}
	return string(*fs)
}

type WarmStartRecord struct {
	EventID              string          `json:"event_id"`
	LogTimestamp         CustomTime      `json:"logtimestamp"`
	Cmd                  string          `json:"cmd"`
	Account              string          `json:"account"`
	SiteName             *FlexibleString `json:"site_name"`
	SiteID               string          `json:"site_id"`
	Gateway              *FlexibleString `json:"gateway"`
	Device               string          `json:"device"`
	FuelPos              *FlexibleString `json:"fuel_pos"`
	DCName               *FlexibleString `json:"dc_name"`
	OldStat              *FlexibleString `json:"old_stat"`
	NewStat              *FlexibleString `json:"new_stat"`
	Year                 *FlexibleString `json:"year"`
	Month                *FlexibleString `json:"month"`
	Day                  *FlexibleString `json:"day"`
	Hour                 *FlexibleString `json:"hour"`
	ComponentState       *FlexibleString `json:"component_state"`
	RebootType           *FlexibleString `json:"reboot_type"`
	DispenserInterrupted *bool           `json:"dispenser_interrupted"`
	UserID               *FlexibleString `json:"userId"`
}

type JSONB struct {
	Data interface{}
}

func (j JSONB) Value() (driver.Value, error) {
	if j.Data == nil {
		return nil, nil
	}
	return json.Marshal(j.Data)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		j.Data = nil
		return nil
	}

	var source []byte
	switch v := value.(type) {
	case []byte:
		source = v
	case string:
		source = []byte(v)
	default:
		return fmt.Errorf("failed to unmarshal JSONB value: %v", value)
	}

	var data interface{}
	if err := json.Unmarshal(source, &data); err != nil {
		return err
	}

	j.Data = data
	return nil
}

func (w *WarmStartRecord) ToJSONB() (JSONB, error) {
	return JSONB{Data: w}, nil
}

type EsDocument struct {
	Index  string          `json:"_index"`
	ID     string          `json:"_id"`
	Source WarmStartRecord `json:"_source"`
}

type Config struct {
	DatabaseURL      string
	RootDir          string
	BatchSize        int
	MaxWorkers       int
	MaxDBConnections int
}

var (
	db           *sql.DB
	accountCache = make(map[string]int64)
	siteCache    = make(map[string]int64)
	cacheMutex   = sync.RWMutex{}
)

func main() {
	log.Println("Starting ElasticDump to PostgreSQL Loader...")

	config := loadConfig()

	if err := initDatabase(config.DatabaseURL, config.MaxDBConnections); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	if err := processFiles(config); err != nil {
		log.Fatal("Failed to process files:", err)
	}

	log.Println("Processing completed successfully!")
}

func loadConfig() Config {
	config := Config{
		DatabaseURL:      getEnv("DATABASE_URL", os.Getenv("DATABASE_URL")),
		RootDir:          getEnv("ROOT_DIR", os.Args[1]),
		BatchSize:        getEnvInt("BATCH_SIZE", 5000),
		MaxWorkers:       getEnvInt("MAX_WORKERS", 4),
		MaxDBConnections: getEnvInt("MAX_DB_CONNECTIONS", 20),
	}

	log.Printf("Configuration loaded:")
	log.Printf("  Root Directory: %s", config.RootDir)
	log.Printf("  Batch Size: %d", config.BatchSize)
	log.Printf("  Max Workers: %d", config.MaxWorkers)
	log.Printf("  Max DB Connections: %d", config.MaxDBConnections)

	return config
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var parsed int
		if n, err := fmt.Sscanf(value, "%d", &parsed); err == nil && n == 1 {
			return parsed
		}
	}
	return defaultValue
}

func initDatabase(databaseURL string, maxConnections int) error {
	var err error
	db, err = sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(maxConnections)
	db.SetMaxIdleConns(maxConnections / 2)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection established")
	return nil
}

func processFiles(config Config) error {
	files, err := discoverJSONFiles(config.RootDir)
	if err != nil {
		return fmt.Errorf("failed to discover files: %w", err)
	}

	log.Printf("Found %d JSON files to process (sorted by name)", len(files))

	batch := make([]WarmStartRecord, 0, config.BatchSize)
	totalProcessed := 0

	for _, file := range files {
		if err := processNDJSONFileForEach(file, &batch, config.BatchSize, &totalProcessed); err != nil {
			log.Printf("Failed to process file %s: %v", file, err)
		}
	}

	if len(batch) > 0 {
		if err := processBatch(batch); err != nil {
			return fmt.Errorf("failed to process final batch: %w", err)
		}
		totalProcessed += len(batch)
		log.Printf("Processed final batch of %d records. Total: %d", len(batch), totalProcessed)
	}

	log.Printf("Finished. Total records processed: %d", totalProcessed)
	return nil
}

func processNDJSONFileForEach(filePath string, batch *[]WarmStartRecord, batchSize int, totalProcessed *int) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	const maxCapacity = 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(buf, maxCapacity)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		if err := processLine(scanner.Text(), filePath, lineNumber, batch, batchSize, totalProcessed); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file %s: %w", filePath, err)
	}

	return nil
}

func processLine(line, filePath string, lineNumber int, batch *[]WarmStartRecord, batchSize int, totalProcessed *int) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}

	var doc EsDocument
	if err := json.Unmarshal([]byte(line), &doc); err != nil {
		log.Printf("Failed to parse line %d in file %s: %v", lineNumber, filePath, err)
		return nil
	}

	if doc.Index != "warm_starts" {
		return nil
	}

	*batch = append(*batch, doc.Source)
	if len(*batch) >= batchSize {
		if err := processBatch(*batch); err != nil {
			return fmt.Errorf("failed to process batch: %w", err)
		}
		*totalProcessed += len(*batch)
		log.Printf("Processed batch of %d records. Total: %d", len(*batch), *totalProcessed)
		*batch = (*batch)[:0]
	}

	return nil
}

func discoverJSONFiles(rootDir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".json" {
				files = append(files, path)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Strings(files)

	return files, nil
}

func processBatch(batch []WarmStartRecord) error {
	validRecords := filterValidRecords(batch)
	if len(validRecords) == 0 {
		log.Printf("No valid records in batch (all had empty device IDs or site IDs)")
		return nil
	}

	if err := ensureAccountsExist(validRecords); err != nil {
		return fmt.Errorf("failed to ensure accounts exist: %w", err)
	}

	if err := ensureSitesExist(validRecords); err != nil {
		return fmt.Errorf("failed to ensure sites exist: %w", err)
	}

	existingDeviceRecords, missingDeviceRecords, err := separateDevicesByExistence(validRecords)
	if err != nil {
		return err
	}

	if err := processMissingDevices(missingDeviceRecords); err != nil {
		return err
	}

	return insertAllOperations(existingDeviceRecords, missingDeviceRecords)
}

func filterValidRecords(batch []WarmStartRecord) []WarmStartRecord {
	validRecords := make([]WarmStartRecord, 0, len(batch))
	for _, record := range batch {
		if strings.TrimSpace(record.Device) == "" {
			log.Printf("Skipping record with empty device ID: event_id=%s", record.EventID)
			continue
		}

		if strings.TrimSpace(record.SiteID) == "" {
			log.Printf("Skipping record with empty site_id: event_id=%s, device=%s",
				record.EventID, record.Device)
			continue
		}

		validRecords = append(validRecords, record)
	}
	return validRecords
}

func separateDevicesByExistence(validRecords []WarmStartRecord) ([]WarmStartRecord, []WarmStartRecord, error) {
	deviceIDs := make(map[string]bool, len(validRecords))
	for _, record := range validRecords {
		deviceIDs[record.Device] = true
	}

	existingDevices, err := getExistingDevices(deviceIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get existing devices: %w", err)
	}

	var existingDeviceRecords, missingDeviceRecords []WarmStartRecord
	for _, record := range validRecords {
		if existingDevices[record.Device] {
			existingDeviceRecords = append(existingDeviceRecords, record)
		} else {
			missingDeviceRecords = append(missingDeviceRecords, record)
		}
	}

	return existingDeviceRecords, missingDeviceRecords, nil
}

func processMissingDevices(missingDeviceRecords []WarmStartRecord) error {
	if len(missingDeviceRecords) == 0 {
		return nil
	}

	if err := createMissingDevices(missingDeviceRecords); err != nil {
		return fmt.Errorf("failed to create missing devices: %w", err)
	}

	return nil
}

func insertAllOperations(existingDeviceRecords, missingDeviceRecords []WarmStartRecord) error {
	if len(existingDeviceRecords) > 0 {
		if err := insertOperations(existingDeviceRecords, true); err != nil {
			return fmt.Errorf("failed to insert operations for existing devices: %w", err)
		}
	}

	if len(missingDeviceRecords) > 0 {
		if err := insertOperations(missingDeviceRecords, true); err != nil {
			return fmt.Errorf("failed to insert operations for missing devices: %w", err)
		}
	}

	return nil
}

func getExistingDevices(deviceIDs map[string]bool) (map[string]bool, error) {
	if len(deviceIDs) == 0 {
		return make(map[string]bool), nil
	}

	ids := make([]interface{}, 0, len(deviceIDs))
	placeholders := make([]string, 0, len(deviceIDs))
	idx := 1
	for deviceID := range deviceIDs {
		deviceIDInt, err := strconv.ParseInt(deviceID, 10, 64)
		if err != nil {
			log.Printf("Warning: Skipping invalid device ID: %s (not a number)", deviceID)
			continue
		}
		ids = append(ids, deviceIDInt)
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		idx++
	}

	if len(ids) == 0 {
		return make(map[string]bool), nil
	}

	var queryBuilder strings.Builder
	queryBuilder.Grow(50 + len(placeholders)*4)
	queryBuilder.WriteString("SELECT id FROM devices WHERE id IN (")
	queryBuilder.WriteString(strings.Join(placeholders, ","))
	queryBuilder.WriteString(") AND deleted_at IS NULL")

	rows, err := db.Query(queryBuilder.String(), ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	existing := make(map[string]bool, len(ids))
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		existing[strconv.FormatInt(id, 10)] = true
	}

	return existing, rows.Err()
}

func ensureAccountsExist(records []WarmStartRecord) error {
	accountNames := make(map[string]bool, len(records))
	for _, record := range records {
		if record.Account != "" {
			accountNames[strings.ToLower(record.Account)] = true
		}
	}

	if len(accountNames) == 0 {
		return nil
	}

	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	for accountName := range accountNames {
		if _, exists := accountCache[accountName]; exists {
			continue
		}

		var accountID int64
		err := db.QueryRow("SELECT id FROM accounts WHERE LOWER(name) = $1 AND deleted_at IS NULL",
			accountName).Scan(&accountID)

		if err == sql.ErrNoRows {
			err := db.QueryRow(`
                INSERT INTO accounts (name, site_group_id, site_count, is_active) 
                VALUES ($1, 0, '-1', FALSE) 
                RETURNING id`,
				accountName).Scan(&accountID)

			if err != nil {
				return fmt.Errorf("failed to create account %s: %w", accountName, err)
			}

			log.Printf("Created new account: %s (ID: %d)", accountName, accountID)
		} else if err != nil {
			return fmt.Errorf("failed to query account %s: %w", accountName, err)
		}

		accountCache[accountName] = accountID
	}

	return nil
}

func ensureSitesExist(records []WarmStartRecord) error {
	uniqueSiteIDs := collectUniqueSiteIDs(records)
	if len(uniqueSiteIDs) == 0 {
		return nil
	}

	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	for siteID, record := range uniqueSiteIDs {
		if _, exists := siteCache[siteID]; exists {
			continue
		}

		if err := ensureSiteExists(siteID, record); err != nil {
			return err
		}
	}

	return nil
}

func collectUniqueSiteIDs(records []WarmStartRecord) map[string]*WarmStartRecord {
	uniqueSiteIDs := make(map[string]*WarmStartRecord)
	for i := range records {
		record := &records[i]
		if record.SiteID != "" {
			if _, exists := uniqueSiteIDs[record.SiteID]; !exists {
				uniqueSiteIDs[record.SiteID] = record
			}
		}
	}
	return uniqueSiteIDs
}

func ensureSiteExists(siteID string, record *WarmStartRecord) error {
	siteIDInt, err := strconv.ParseInt(siteID, 10, 64)
	if err != nil {
		log.Printf("Warning: Invalid site_id '%s' (not a number): event_id=%s", siteID, record.EventID)
		return nil
	}

	var dbSiteID int64
	err = db.QueryRow("SELECT id FROM sites WHERE id = $1 AND deleted_at IS NULL",
		siteIDInt).Scan(&dbSiteID)

	if err == sql.ErrNoRows {
		return createSite(siteID, siteIDInt, record)
	}

	if err != nil {
		return fmt.Errorf("failed to query site %s: %w", siteID, err)
	}

	siteCache[siteID] = dbSiteID
	return nil
}

func createSite(siteID string, siteIDInt int64, record *WarmStartRecord) error {
	log.Printf("Site %s not found in database, creating new site", siteID)

	accountID, exists := accountCache[strings.ToLower(record.Account)]
	if !exists {
		return fmt.Errorf("account '%s' not found in cache for site %s: event_id=%s",
			record.Account, siteID, record.EventID)
	}

	siteName := "N/A"
	if record.SiteName != nil {
		siteName = flexibleStringToString(record.SiteName)
	}

	var dbSiteID int64
	err := db.QueryRow(`
        INSERT INTO sites (id, account_id, store_number, site_name, is_active) 
        VALUES ($1, $2, $3, $4, FALSE) 
        RETURNING id`,
		siteIDInt, accountID, siteID, siteName).Scan(&dbSiteID)

	if err != nil {
		return fmt.Errorf("failed to create site %s: %w (event_id=%s)", siteID, err, record.EventID)
	}

	log.Printf("Created new site: id=%d, store_number=%s, name=%s", dbSiteID, siteID, siteName)
	siteCache[siteID] = dbSiteID
	return nil
}

func createMissingDevices(records []WarmStartRecord) error {
	deviceMap := buildDeviceMap(records)

	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	for deviceID, record := range deviceMap {
		if err := createDevice(deviceID, record); err != nil {
			return err
		}
	}

	return nil
}

func buildDeviceMap(records []WarmStartRecord) map[string]*WarmStartRecord {
	deviceMap := make(map[string]*WarmStartRecord, len(records))
	for i := range records {
		record := &records[i]
		if record.Device != "" {
			if _, exists := deviceMap[record.Device]; !exists {
				deviceMap[record.Device] = record
			}
		}
	}
	return deviceMap
}

func createDevice(deviceID string, record *WarmStartRecord) error {
	if record.Device == "" {
		log.Printf("Skipping device creation: empty device ID: event_id=%s", record.EventID)
		return nil
	}

	if record.SiteID == "" {
		log.Printf("Skipping device creation for device %s: empty site_id (event_id=%s)",
			deviceID, record.EventID)
		return nil
	}

	deviceIDInt, err := strconv.ParseInt(record.Device, 10, 64)
	if err != nil {
		log.Printf("Skipping device creation: invalid device ID (not a number): %s (event_id=%s)",
			record.Device, record.EventID)
		return nil
	}

	siteID, err := getSiteIDFromCache(record.SiteID, deviceID, record.EventID)
	if err != nil {
		return err
	}

	parentDeviceID := parseParentDeviceID(record.Gateway, deviceID)

	if err := insertDevice(deviceIDInt, siteID, parentDeviceID); err != nil {
		return fmt.Errorf("failed to create device %s (site_id: %s, db_site_id: %d, parent_device_id: %d): %w (event_id=%s)",
			deviceID, record.SiteID, siteID, parentDeviceID, err, record.EventID)
	}

	log.Printf("Created new device: %s at site %s (site DB ID: %d, parent_device_id: %d)",
		deviceID, record.SiteID, siteID, parentDeviceID)
	return nil
}

func getSiteIDFromCache(siteIDStr, deviceID, eventID string) (int64, error) {
	siteID, exists := siteCache[siteIDStr]
	if !exists {
		return 0, fmt.Errorf("site not found in cache for device %s (site_id: %s, event_id=%s)",
			deviceID, siteIDStr, eventID)
	}

	if siteID == 0 {
		return 0, fmt.Errorf("invalid site ID (0) for device %s (site_id: %s, event_id=%s)",
			deviceID, siteIDStr, eventID)
	}

	return siteID, nil
}

func parseParentDeviceID(gateway *FlexibleString, deviceID string) int64 {
	if gateway == nil {
		return 0
	}

	gatewayStr := flexibleStringToString(gateway)
	if gatewayStr == "N/A" || gatewayStr == "" {
		return 0
	}

	parentDeviceID, err := strconv.ParseInt(gatewayStr, 10, 64)
	if err != nil {
		log.Printf("Warning: Invalid gateway/parent_device_id '%s' for device %s, using 0",
			gatewayStr, deviceID)
		return 0
	}

	return parentDeviceID
}

func insertDevice(deviceIDInt, siteID, parentDeviceID int64) error {
	_, err := db.Exec(`
        INSERT INTO devices (id, site_id, parent_device_id, is_active) 
        VALUES ($1, $2, $3, FALSE) 
        ON CONFLICT (id) DO NOTHING`,
		deviceIDInt, siteID, parentDeviceID)
	return err
}

func insertOperations(records []WarmStartRecord, isActive bool) error {
	if len(records) == 0 {
		return nil
	}

	chunkSize := 1000
	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]
		if err := insertOperationChunk(chunk, isActive); err != nil {
			return err
		}
	}

	return nil
}

func flexibleStringToString(fs *FlexibleString) string {
	if fs == nil {
		return "N/A"
	}
	s := fs.String()
	if s == "" {
		return "N/A"
	}
	return s
}

func insertOperationChunk(records []WarmStartRecord, isActive bool) error {
	values := make([]string, 0, len(records))
	args := make([]interface{}, 0, len(records)*20)

	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	argIdx := 1
	for _, record := range records {
		placeholder, recordArgs, nextIdx, err := prepareRecordForInsert(record, argIdx, isActive)
		if err != nil {
			continue
		}
		values = append(values, placeholder)
		args = append(args, recordArgs...)
		argIdx = nextIdx
	}

	if len(args) == 0 {
		return nil
	}

	var queryBuilder strings.Builder
	queryBuilder.Grow(200 + len(values)*30)
	queryBuilder.WriteString(`
        INSERT INTO device_operations 
        (event_id, device_id, log_timestamp, cmd, local_id, site_id, dc_name, old_stat, new_stat, 
         year, month, day, hour, component_state, reboot_type, dispenser_interrupted, user_id, is_active, additional_info, created_at) 
        VALUES `)
	queryBuilder.WriteString(strings.Join(values, ","))

	_, err := db.Exec(queryBuilder.String(), args...)
	if err != nil {
		if strings.Contains(err.Error(), "no partition") || strings.Contains(err.Error(), "partition") {
			return insertOperationsWithPartitionFallback(records, isActive)
		}
		if len(records) > 0 {
			log.Printf("Insert error: %v (sample event_id=%s)", err, records[0].EventID)
		}
		return err
	}

	return nil
}

func insertOperationsWithPartitionFallback(records []WarmStartRecord, isActive bool) error {
	insertQuery := `
        INSERT INTO device_operations 
        (event_id, device_id, log_timestamp, cmd, local_id, site_id, dc_name, old_stat, new_stat, 
         year, month, day, hour, component_state, reboot_type, dispenser_interrupted, user_id, is_active, additional_info, created_at) 
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`

	successCount := 0
	errorCount := 0

	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	for _, record := range records {
		deviceIDInt, err := strconv.ParseInt(record.Device, 10, 64)
		if err != nil {
			log.Printf("Warning: Skipping record with invalid device_id '%s': %v (event_id=%s)",
				record.Device, err, record.EventID)
			errorCount++
			continue
		}

		siteIDInt, exists := siteCache[record.SiteID]
		if !exists {
			log.Printf("Warning: Site ID not found in cache for store_number '%s' (event_id=%s)",
				record.SiteID, record.EventID)
			errorCount++
			continue
		}

		jsonbData, jsonErr := record.ToJSONB()
		if jsonErr != nil {
			log.Printf("Warning: Failed to convert record to JSONB for event_id %s: %v",
				record.EventID, jsonErr)
			jsonbData = JSONB{Data: map[string]interface{}{}}
		}

		utcTimestamp := record.LogTimestamp.Time.UTC()
		createdAt := utcTimestamp

		_, err = db.Exec(insertQuery,
			record.EventID,
			deviceIDInt,
			utcTimestamp,
			record.Cmd,
			flexibleStringToString(record.FuelPos),
			siteIDInt,
			flexibleStringToString(record.DCName),
			flexibleStringToString(record.OldStat),
			flexibleStringToString(record.NewStat),
			flexibleStringToString(record.Year),
			flexibleStringToString(record.Month),
			flexibleStringToString(record.Day),
			flexibleStringToString(record.Hour),
			flexibleStringToString(record.ComponentState),
			flexibleStringToString(record.RebootType),
			boolOrFalse(record.DispenserInterrupted),
			flexibleStringToString(record.UserID),
			isActive,
			jsonbData,
			createdAt,
		)

		if err != nil {
			if strings.Contains(err.Error(), "no partition") || strings.Contains(err.Error(), "partition") {
				log.Printf("Partition error: Skipping record event_id=%s, log_timestamp=%s (partition may not exist for this date)",
					record.EventID, utcTimestamp.Format("2006-01-02 15:04:05"))
				errorCount++
				continue
			}
			log.Printf("Error inserting record event_id=%s: %v", record.EventID, err)
			errorCount++
			continue
		}

		successCount++
	}

	log.Printf("Partition fallback completed: %d succeeded, %d failed out of %d total",
		successCount, errorCount, len(records))

	if errorCount == len(records) {
		return fmt.Errorf("all %d records failed to insert due to partition errors", len(records))
	}

	return nil
}

func prepareRecordForInsert(record WarmStartRecord, startArgIdx int, isActive bool) (string, []interface{}, int, error) {
	deviceIDInt, err := strconv.ParseInt(record.Device, 10, 64)
	if err != nil {
		log.Printf("Warning: Skipping record with invalid device_id '%s': %v (event_id=%s)",
			record.Device, err, record.EventID)
		return "", nil, startArgIdx, err
	}

	siteIDInt, exists := siteCache[record.SiteID]
	if !exists {
		log.Printf("Warning: Site ID not found in cache for store_number '%s' (event_id=%s)",
			record.SiteID, record.EventID)
		return "", nil, startArgIdx, fmt.Errorf("site not found")
	}

	jsonbData, jsonErr := record.ToJSONB()
	if jsonErr != nil {
		log.Printf("Warning: Failed to convert record to JSONB for event_id %s: %v",
			record.EventID, jsonErr)
		jsonbData = JSONB{Data: map[string]interface{}{}}
	}

	placeholders := make([]string, 20)
	argIdx := startArgIdx
	for j := 0; j < 20; j++ {
		placeholders[j] = fmt.Sprintf("$%d", argIdx)
		argIdx++
	}
	placeholder := fmt.Sprintf("(%s)", strings.Join(placeholders, ", "))

	utcTimestamp := record.LogTimestamp.Time.UTC()
	createdAt := utcTimestamp

	recordArgs := []interface{}{
		record.EventID,
		deviceIDInt,
		utcTimestamp,
		record.Cmd,
		flexibleStringToString(record.FuelPos),
		siteIDInt,
		flexibleStringToString(record.DCName),
		flexibleStringToString(record.OldStat),
		flexibleStringToString(record.NewStat),
		flexibleStringToString(record.Year),
		flexibleStringToString(record.Month),
		flexibleStringToString(record.Day),
		flexibleStringToString(record.Hour),
		flexibleStringToString(record.ComponentState),
		flexibleStringToString(record.RebootType),
		boolOrFalse(record.DispenserInterrupted),
		flexibleStringToString(record.UserID),
		isActive,
		jsonbData,
		createdAt,
	}

	return placeholder, recordArgs, argIdx, nil
}

func boolOrFalse(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}
