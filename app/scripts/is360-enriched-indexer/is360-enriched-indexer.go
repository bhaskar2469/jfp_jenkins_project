package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kinesis"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fastjson"
)

const (
	BATCH_SIZE                 = 1000
	INSITE_360_ENRICHED        = "is360_enriched_v2"
	TIME_LAYOUT                = "Monday, January 2, 2006 3:04:05 PM"
	START_TIME                 = "Tuesday, June 02, 2025 01:00:00 AM"
	BUFFER_SIZE                = 5000
	MAX_BULK_SIZE              = 10 * 1024 * 1024
	ELASTICSEARCH_TIMEOUT      = 60 * time.Second
	RECORD_CHANNEL_SIZE        = 10000
	POSTGRES_TIMEOUT           = 90 * time.Second
	FlowType      = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-flow-rate.json"
	AlarmType     = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-alarm-event.json"
	ExceptionType = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-exception-event.json"
)

var WORKER_POOL_SIZE = runtime.NumCPU() * 4

var config *commons.Config
var logger *commons.Logger
var elastic *commons.Elastic
var db *commons.DB
var jsonParser = &fastjson.Parser{}

var recordPool = sync.Pool{
	New: func() interface{} {
		return make([]*kinesis.Record, 0, BATCH_SIZE)
	},
}

var bufferPool = sync.Pool{
	New: func() interface{} {
		buf := bytes.NewBuffer(make([]byte, 0, MAX_BULK_SIZE))
		return buf
	},
}

type Metrics struct {
	recordsProcessed    int64
	batchesIndexed      int64
	errors              int64
	pgFlowInserted      int64
	pgAlarmInserted     int64
	pgExceptionInserted int64
	pgErrors            int64
}

var metrics Metrics

type RecordBatch struct {
	records []*kinesis.Record
	shardID string
}

type RecordProcessor struct {
	recordChan  chan RecordBatch
	bulkIndexer *BulkIndexer
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

type BulkIndexer struct {
	batchChan chan RecordBatch
	ctx       context.Context
	wg        sync.WaitGroup
}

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

	flag.Parse()

	if *logFilePath == "" || *configPath == "" {
		log.Fatal("Error: Please Provide Required Arguments")
		flag.Usage()
		os.Exit(1)
	}

	config, err = commons.GetConfig(*configPath)
	if err != nil {
		log.Fatalf("Error Initializing Config: %v", err)
	}

	elastic, err = commons.GetElastic(config.ElasticConfig)
	if err != nil {
		log.Fatalf("Error Initializing ElasticSearch: %v", err)
	}

	db, err = commons.GetOLAPDB(config.DBConfig.Postgres)
	if err != nil {
		log.Fatalf("Error Initializing Postgres: %v", err)
	}

	llogLevel, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		log.Fatalf("Error Parsing Log Level: %v", err)
	}

	logger = commons.GetLogger(*logFilePath, llogLevel)

	go reportMetrics()
}

func process() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	creds := credentials.NewCredentials(&credentials.StaticProvider{
		Value: credentials.Value{
			AccessKeyID:     config.KinesisConfig.AWSAccessKey,
			SecretAccessKey: config.KinesisConfig.AWSSecretKey,
		},
	})

	awsSession, err := session.NewSession(&aws.Config{
		Region:      aws.String(config.KinesisConfig.AWSRegion),
		Credentials: creds,
		MaxRetries:  aws.Int(5),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	})

	if err != nil {
		log.Fatalf("Failed to create aws session: %v", err)
	}

	kinesisClient := kinesis.New(awsSession)

	streamDesc, err := kinesisClient.DescribeStream(&kinesis.DescribeStreamInput{
		StreamName: aws.String(config.KinesisConfig.StreamName),
	})
	if err != nil {
		log.Fatalf("Error describing stream: %s", err)
	}

	processor := NewRecordProcessor(ctx)
	processor.Start()
	defer processor.Stop()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, runtime.NumCPU()*2)

	for _, shard := range streamDesc.StreamDescription.Shards {
		wg.Add(1)
		go func(shardID string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			processShardOptimized(ctx, kinesisClient, shardID, processor)
		}(*shard.ShardId)
	}

	wg.Wait()
}

func NewRecordProcessor(ctx context.Context) *RecordProcessor {
	procCtx, cancel := context.WithCancel(ctx)

	processor := &RecordProcessor{
		recordChan: make(chan RecordBatch, RECORD_CHANNEL_SIZE),
		ctx:        procCtx,
		cancel:     cancel,
	}

	processor.bulkIndexer = NewBulkIndexer(procCtx)
	return processor
}

func (rp *RecordProcessor) Start() {
	rp.bulkIndexer.Start()

	for i := 0; i < WORKER_POOL_SIZE; i++ {
		rp.wg.Add(1)
		go rp.worker()
	}
}

func (rp *RecordProcessor) Stop() {
	close(rp.recordChan)
	rp.wg.Wait()
	rp.bulkIndexer.Stop()
	rp.cancel()
}

func (rp *RecordProcessor) Submit(batch RecordBatch) {
	select {
	case rp.recordChan <- batch:
	case <-rp.ctx.Done():
		return
	}
}

func (rp *RecordProcessor) worker() {
	defer rp.wg.Done()

	for {
		select {
		case batch, ok := <-rp.recordChan:
			if !ok {
				return
			}
			rp.processBatch(batch)
		case <-rp.ctx.Done():
			return
		}
	}
}

func (rp *RecordProcessor) processBatch(batch RecordBatch) {
	if len(batch.records) == 0 {
		return
	}

	rp.bulkIndexer.Submit(batch)
	atomic.AddInt64(&metrics.recordsProcessed, int64(len(batch.records)))
}

func NewBulkIndexer(ctx context.Context) *BulkIndexer {
	return &BulkIndexer{
		batchChan: make(chan RecordBatch, BUFFER_SIZE),
		ctx:       ctx,
	}
}

func (bi *BulkIndexer) Start() {
	for i := 0; i < 4; i++ {
		bi.wg.Add(1)
		go bi.bulkWorker()
	}
}

func (bi *BulkIndexer) Stop() {
	close(bi.batchChan)
	bi.wg.Wait()
}

func (bi *BulkIndexer) Submit(batch RecordBatch) {
	select {
	case bi.batchChan <- batch:
	case <-bi.ctx.Done():
	}
}

func (bi *BulkIndexer) bulkWorker() {
	defer bi.wg.Done()

	buffer := bufferPool.Get().(*bytes.Buffer)
	defer bufferPool.Put(buffer)

	var batches []RecordBatch
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case batch, ok := <-bi.batchChan:
			if !ok {
				if len(batches) > 0 {
					bi.processBulkBatches(batches, buffer)
				}
				return
			}

			batches = append(batches, batch)

			if len(batches) >= 10 || bi.estimateSize(batches) >= MAX_BULK_SIZE/2 {
				bi.processBulkBatches(batches, buffer)
				batches = batches[:0]
			}

		case <-ticker.C:
			if len(batches) > 0 {
				bi.processBulkBatches(batches, buffer)
				batches = batches[:0]
			}

		case <-bi.ctx.Done():
			return
		}
	}
}

func (bi *BulkIndexer) estimateSize(batches []RecordBatch) int {
	size := 0
	for _, batch := range batches {
		for _, record := range batch.records {
			size += len(record.Data) + 100
		}
	}
	return size
}

func (bi *BulkIndexer) processBulkBatches(batches []RecordBatch, buffer *bytes.Buffer) {
	buffer.Reset()

	totalRecords := 0
	for _, batch := range batches {
		totalRecords += len(batch.records)
		bi.buildBulkRequest(batch.records, buffer)
	}

	var wg sync.WaitGroup

	if buffer.Len() > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := bi.executeBulkRequest(buffer); err != nil {
				logger.Errorf("Bulk indexing failed: %v", err)
				atomic.AddInt64(&metrics.errors, 1)
			} else {
				atomic.AddInt64(&metrics.batchesIndexed, 1)
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		insertToPostgres(batches)
	}()

	wg.Wait()
}

func (bi *BulkIndexer) buildBulkRequest(records []*kinesis.Record, buffer *bytes.Buffer) {
	for _, record := range records {
		value, err := jsonParser.ParseBytes(record.Data)
		if err != nil {
			continue
		}

		messageIDBytes := value.GetStringBytes("messageId")
		if len(messageIDBytes) == 0 {
			continue
		}

		messageID := unsafeString(messageIDBytes)

		if timestampBytes := value.GetStringBytes("publishedTimestampUTC"); len(timestampBytes) > 0 {
			logger.Infof("processing messageId: %s, timestamp: %s", messageID, unsafeString(timestampBytes))
		} else {
			logger.Infof("processing messageId: %s", messageID)
		}

		buffer.WriteString(`{"index":{"_index":"`)
		buffer.WriteString(INSITE_360_ENRICHED)
		buffer.WriteString(`","_id":"`)
		buffer.WriteString(messageID)
		buffer.WriteString(`"}}`)
		buffer.WriteByte('\n')
		buffer.Write(record.Data)
		buffer.WriteByte('\n')
	}
}

func (bi *BulkIndexer) executeBulkRequest(buffer *bytes.Buffer) error {
	ctx, cancel := context.WithTimeout(context.Background(), ELASTICSEARCH_TIMEOUT)
	defer cancel()

	res, err := elastic.Client.Bulk(
		bytes.NewReader(buffer.Bytes()),
		elastic.Client.Bulk.WithContext(ctx),
		elastic.Client.Bulk.WithRefresh("false"),
		elastic.Client.Bulk.WithTimeout(ELASTICSEARCH_TIMEOUT),
	)

	if err != nil {
		return fmt.Errorf("bulk request failed: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk request failed: %s", res.String())
	}

	return nil
}

func insertToPostgres(batches []RecordBatch) {
	ctx, cancel := context.WithTimeout(context.Background(), POSTGRES_TIMEOUT)
	defer cancel()

	totalRecords := 0
	for _, b := range batches {
		totalRecords += len(b.records)
	}

	nowTime := time.Now()
	var flows, alarms, exceptions [][]interface{}
	unknownEventTypes := make(map[string]int)

	for _, batch := range batches {
		for _, record := range batch.records {
			var doc map[string]interface{}
			if err := json.Unmarshal(record.Data, &doc); err != nil {
				logger.Warnf("PG: skip record, json unmarshal error: %v", err)
				continue
			}

			eventType, _ := doc["eventType"].(string)
			switch eventType {
			case FlowType:
				flows = append(flows, mapFlowRow(doc, nowTime))
			case AlarmType:
				alarms = append(alarms, mapAlarmRow(doc, nowTime))
			case ExceptionType:
				exceptions = append(exceptions, mapExceptionRow(doc, nowTime))
			default:
				unknownEventTypes[eventType]++
			}
		}
	}

	logger.Infof("PG: batch total=%d, flows=%d, alarms=%d, exceptions=%d, unknown=%v", totalRecords, len(flows), len(alarms), len(exceptions), unknownEventTypes)

	if len(flows) > 0 {
		inserted, err := insertFlowBatchPG(ctx, flows)
		if err != nil {
			logger.Errorf("PG flow insert: %v", err)
			atomic.AddInt64(&metrics.pgErrors, 1)
		} else {
			atomic.AddInt64(&metrics.pgFlowInserted, int64(inserted))
			logger.Infof("PG flow: inserted %d rows into dispenser_flow_events", inserted)
		}
	}
	if len(alarms) > 0 {
		inserted, err := insertAlarmBatchPG(ctx, alarms)
		if err != nil {
			logger.Errorf("PG alarm insert: %v", err)
			atomic.AddInt64(&metrics.pgErrors, 1)
		} else {
			atomic.AddInt64(&metrics.pgAlarmInserted, int64(inserted))
			logger.Infof("PG alarm: inserted %d rows into dispenser_alarm_events", inserted)
		}
	}
	if len(exceptions) > 0 {
		inserted, err := insertExceptionBatchPG(ctx, exceptions)
		if err != nil {
			logger.Errorf("PG exception insert: %v", err)
			atomic.AddInt64(&metrics.pgErrors, 1)
		} else {
			atomic.AddInt64(&metrics.pgExceptionInserted, int64(inserted))
			logger.Infof("PG exception: inserted %d rows into dispenser_exception_events", inserted)
		}
	}
}

func mapFlowRow(doc map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(doc, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "sourceDeviceType" && k != "gradeId" && k != "transactionVolume" &&
			k != "transactionTime" && k != "transactionPeakFlow" && k != "meterFlowRates" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		pgString(doc["messageId"]),
		pgInt64(payload["pumpLocalId"]),
		pgInt64(doc["i360siteId"]),
		pgString(payload["sourceDeviceType"]),
		pgInt(payload["gradeId"]),
		pgInt(payload["transactionVolume"]),
		pgInt(payload["transactionTime"]),
		pgInt(payload["transactionPeakFlow"]),
		pgJSONB(payload["meterFlowRates"]),
		pgTime(doc["publishedTimestampUTC"]),
		pgJSONB(addInfo),
		true, nowTime, nowTime, nil,
	}
}

func mapAlarmRow(doc map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(doc, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "alarmCategory" && k != "alarmType" && k != "alarmState" &&
			k != "alarmTimestamp" && k != "recommendedAction" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		pgString(doc["messageId"]),
		pgInt64(payload["pumpLocalId"]),
		pgInt64(doc["i360siteId"]),
		pgString(payload["alarmCategory"]),
		pgString(payload["alarmType"]),
		pgString(payload["alarmState"]),
		pgTime(payload["alarmTimestamp"]),
		pgString(payload["recommendedAction"]),
		pgTime(doc["publishedTimestampUTC"]),
		pgJSONB(addInfo),
		true, nowTime, nowTime, nil,
	}
}

func mapExceptionRow(doc map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(doc, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "exceptionCategory" && k != "exceptionType" && k != "exceptionTimestamp" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		pgString(doc["messageId"]),
		pgInt64(payload["pumpLocalId"]),
		pgInt64(doc["i360siteId"]),
		pgString(payload["exceptionCategory"]),
		pgString(payload["exceptionType"]),
		pgTime(payload["exceptionTimestamp"]),
		pgTime(doc["publishedTimestampUTC"]),
		pgJSONB(addInfo),
		true, nowTime, nowTime, nil,
	}
}

func insertFlowBatchPG(ctx context.Context, rows [][]interface{}) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	stmt, err := db.Core.PrepareContext(ctx, `INSERT INTO dispenser_flow_events
		(message_id, local_id, site_id, source_device_type, grade_id, transaction_volume,
		 transaction_time, transaction_peak_flow, meter_flow_rates, published_timestamp_utc,
		 additional_info, is_active, created_at, updated_at, deleted_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		ON CONFLICT (message_id) DO NOTHING`)
	if err != nil {
		return 0, fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	skipped := 0
	for _, row := range rows {
		result, err := stmt.ExecContext(ctx, row...)
		if err != nil {
			logger.Warnf("PG flow insert row (message_id=%v): %v", row[0], err)
			continue
		}
		if n, _ := result.RowsAffected(); n > 0 {
			inserted++
		} else {
			skipped++
		}
	}
	if skipped > 0 {
		logger.Infof("PG flow: skipped %d duplicate rows", skipped)
	}

	return inserted, nil
}

func insertAlarmBatchPG(ctx context.Context, rows [][]interface{}) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	stmt, err := db.Core.PrepareContext(ctx, `INSERT INTO dispenser_alarm_events
		(message_id, local_id, site_id, alarm_category, alarm_type, alarm_state,
		 alarm_timestamp, recommended_action, published_timestamp_utc,
		 additional_info, is_active, created_at, updated_at, deleted_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		ON CONFLICT (message_id) DO NOTHING`)
	if err != nil {
		return 0, fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	skipped := 0
	for _, row := range rows {
		result, err := stmt.ExecContext(ctx, row...)
		if err != nil {
			logger.Warnf("PG alarm insert row (message_id=%v): %v", row[0], err)
			continue
		}
		if n, _ := result.RowsAffected(); n > 0 {
			inserted++
		} else {
			skipped++
		}
	}
	if skipped > 0 {
		logger.Infof("PG alarm: skipped %d duplicate rows", skipped)
	}

	return inserted, nil
}

func insertExceptionBatchPG(ctx context.Context, rows [][]interface{}) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	stmt, err := db.Core.PrepareContext(ctx, `INSERT INTO dispenser_exception_events
		(message_id, local_id, site_id, exception_category, exception_type,
		 exception_timestamp, published_timestamp_utc, additional_info,
		 is_active, created_at, updated_at, deleted_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (message_id) DO NOTHING`)
	if err != nil {
		return 0, fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	skipped := 0
	for _, row := range rows {
		result, err := stmt.ExecContext(ctx, row...)
		if err != nil {
			logger.Warnf("PG exception insert row (message_id=%v): %v", row[0], err)
			continue
		}
		if n, _ := result.RowsAffected(); n > 0 {
			inserted++
		} else {
			skipped++
		}
	}
	if skipped > 0 {
		logger.Infof("PG exception: skipped %d duplicate rows", skipped)
	}

	return inserted, nil
}

func getMap(doc map[string]interface{}, field string) map[string]interface{} {
	m, _ := doc[field].(map[string]interface{})
	return m
}

func pgString(val interface{}) string {
	if val == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", val))
}

func pgInt64(val interface{}) interface{} {
	switch v := val.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case string:
		if v == "" {
			return nil
		}
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err == nil {
			return i
		}
		return nil
	}
	return nil
}

func pgInt(val interface{}) interface{} {
	switch v := val.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		if v == "" {
			return nil
		}
		var i int
		if _, err := fmt.Sscanf(v, "%d", &i); err == nil {
			return i
		}
		return nil
	}
	return nil
}

func pgTime(val interface{}) interface{} {
	if s, ok := val.(string); ok && s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
		if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
			return t
		}
		if t, err := time.Parse("2006-01-02T15:04:05.000", s); err == nil {
			return t
		}
		return nil
	}
	return nil
}

func pgJSONB(val interface{}) string {
	if val == nil {
		return "{}"
	}
	b, _ := json.Marshal(val)
	return string(b)
}

func processShardOptimized(ctx context.Context, kinesisClient *kinesis.Kinesis, shardID string, processor *RecordProcessor) {
	logger.Infof("processing shardId %s", shardID)

	backoff := time.Second
	maxBackoff := 30 * time.Second

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		iterator, err := getShardIterator(kinesisClient, shardID)
		if err != nil {
			logger.Errorf("Error getting shard iterator: %v", err)
			time.Sleep(time.Second)
			continue
		}

		backoff = processRecordsOptimized(ctx, kinesisClient, shardID, iterator, backoff, maxBackoff, processor)
	}
}

func processRecordsOptimized(ctx context.Context, kinesisClient *kinesis.Kinesis, shardID string, iterator *string, backoff, maxBackoff time.Duration, processor *RecordProcessor) time.Duration {
	records := recordPool.Get().([]*kinesis.Record)
	records = records[:0]
	defer recordPool.Put(records)

	for iterator != nil {
		select {
		case <-ctx.Done():
			return backoff
		default:
		}

		output, err := getRecords(kinesisClient, iterator)
		if err != nil {
			return handleRecordError(err, shardID, backoff, maxBackoff)
		}

		backoff = time.Second

		for _, record := range output.Records {
			records = append(records, record)
			if len(records) >= BATCH_SIZE {
				processor.Submit(RecordBatch{
					records: copyRecords(records),
					shardID: shardID,
				})
				records = records[:0]
			}
		}

		if len(output.Records) == 0 {
			time.Sleep(50 * time.Millisecond)
		}

		iterator = output.NextShardIterator
	}

	if len(records) > 0 {
		processor.Submit(RecordBatch{
			records: copyRecords(records),
			shardID: shardID,
		})
	}

	return backoff
}

func copyRecords(records []*kinesis.Record) []*kinesis.Record {
	copied := make([]*kinesis.Record, len(records))
	copy(copied, records)
	return copied
}

func getShardIterator(kinesisClient *kinesis.Kinesis, shardID string) (*string, error) {
	ts, err := time.Parse(TIME_LAYOUT, START_TIME)
	if err != nil {
		return nil, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	input := &kinesis.GetShardIteratorInput{
		ShardId:           aws.String(shardID),
		StreamName:        aws.String(config.KinesisConfig.StreamName),
		ShardIteratorType: aws.String(kinesis.ShardIteratorTypeAtTimestamp),
		Timestamp:         aws.Time(ts),
	}

	shardIter, err := kinesisClient.GetShardIterator(input)
	if err != nil {
		return nil, fmt.Errorf("error getting shard iterator for shard %s: %v", shardID, err)
	}

	return shardIter.ShardIterator, nil
}

func getRecords(kinesisClient *kinesis.Kinesis, iterator *string) (*kinesis.GetRecordsOutput, error) {
	input := &kinesis.GetRecordsInput{
		ShardIterator: iterator,
		Limit:         aws.Int64(int64(BATCH_SIZE)),
	}
	return kinesisClient.GetRecords(input)
}

func handleRecordError(err error, shardID string, backoff, maxBackoff time.Duration) time.Duration {
	if aerr, ok := err.(awserr.Error); ok {
		switch aerr.Code() {
		case kinesis.ErrCodeProvisionedThroughputExceededException:
			logger.Warnf("Rate limit exceeded for shard %s, backing off for %v", shardID, backoff)
			time.Sleep(backoff)
			return min(backoff*2, maxBackoff)
		case "ExpiredIteratorException":
			logger.Warnf("Iterator expired for shard %s, getting new iterator", shardID)
			return backoff
		}
	}

	logger.Errorf("Error getting records from shard %s: %v", shardID, err)
	time.Sleep(time.Second)
	return backoff
}

func unsafeString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func reportMetrics() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		processed := atomic.LoadInt64(&metrics.recordsProcessed)
		batches := atomic.LoadInt64(&metrics.batchesIndexed)
		errors := atomic.LoadInt64(&metrics.errors)
		pgFlows := atomic.LoadInt64(&metrics.pgFlowInserted)
		pgAlarms := atomic.LoadInt64(&metrics.pgAlarmInserted)
		pgExceptions := atomic.LoadInt64(&metrics.pgExceptionInserted)
		pgErrors := atomic.LoadInt64(&metrics.pgErrors)

		logger.Infof("Metrics - Records: %d, ES Batches: %d, ES Errors: %d, PG Flow: %d, PG Alarm: %d, PG Exception: %d, PG Errors: %d",
			processed, batches, errors, pgFlows, pgAlarms, pgExceptions, pgErrors)
	}
}
