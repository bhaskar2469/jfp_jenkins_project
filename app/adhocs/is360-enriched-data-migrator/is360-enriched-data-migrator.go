package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	FlowType      = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-flow-rate.json"
	AlarmType     = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-alarm-event.json"
	ExceptionType = "http://schemas.gilbarco.com/json/public/streams/v1/dispenser-exception-event.json"
	BATCH_SIZE    = 1000
	REPORT_EVERY  = 10000
	REPORT_SEC    = 60
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run script.go <jsonl-file-path>")
		return
	}
	filePath := os.Args[1]
	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer conn.Close(context.Background())

	f, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	nowTime := time.Now()
	flows, alarms, exceptions := [][]interface{}{}, [][]interface{}{}, [][]interface{}{}
	eventCount, flowCount, alarmCount, exceptionCount := 0, 0, 0, 0
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, len(buf))
	lastReport := time.Now()

	fmt.Printf("[%s] Starting ETL from Elastic dump: %s\n", nowTime.Format("2006-01-02 15:04:05"), filePath)
	start := time.Now()
	for scanner.Scan() {
		eventCount++
		var doc map[string]interface{}
		if err := json.Unmarshal(scanner.Bytes(), &doc); err != nil {
			fmt.Printf("[WARN] Malformed JSON at line %d\n", eventCount)
			continue
		}
		source, ok := doc["_source"].(map[string]interface{})
		if !ok {
			fmt.Printf("[WARN] Missing _source field at line %d\n", eventCount)
			continue
		}
		typ, _ := source["eventType"].(string)
		switch typ {
		case FlowType:
			flows = append(flows, mapFlowRow(source, nowTime))
			flowCount++
			if len(flows) >= BATCH_SIZE {
				fmt.Printf("[%s] Inserting %d flow events at line %d\n", ts(), BATCH_SIZE, eventCount)
				insertFlowBatch(conn, flows)
				flows = flows[:0]
			}
		case AlarmType:
			alarms = append(alarms, mapAlarmRow(source, nowTime))
			alarmCount++
			if len(alarms) >= BATCH_SIZE {
				fmt.Printf("[%s] Inserting %d alarm events at line %d\n", ts(), BATCH_SIZE, eventCount)
				insertAlarmBatch(conn, alarms)
				alarms = alarms[:0]
			}
		case ExceptionType:
			exceptions = append(exceptions, mapExceptionRow(source, nowTime))
			exceptionCount++
			if len(exceptions) >= BATCH_SIZE {
				fmt.Printf("[%s] Inserting %d exception events at line %d\n", ts(), BATCH_SIZE, eventCount)
				insertExceptionBatch(conn, exceptions)
				exceptions = exceptions[:0]
			}
		default:
			fmt.Printf("[WARN] Unknown eventType at line %d: %v\n", eventCount, typ)
		}
		if eventCount%REPORT_EVERY == 0 || time.Since(lastReport).Seconds() > float64(REPORT_SEC) {
			fmt.Printf("[%s] Progress: %d lines (Flow: %d, Alarm: %d, Exception: %d)\n", ts(), eventCount, flowCount, alarmCount, exceptionCount)
			lastReport = time.Now()
		}
	}
	// Final flush
	if len(flows) > 0 {
		fmt.Printf("[DONE] Final insert: %d flow events\n", len(flows))
		insertFlowBatch(conn, flows)
	}
	if len(alarms) > 0 {
		fmt.Printf("[DONE] Final insert: %d alarm events\n", len(alarms))
		insertAlarmBatch(conn, alarms)
	}
	if len(exceptions) > 0 {
		fmt.Printf("[DONE] Final insert: %d exception events\n", len(exceptions))
		insertExceptionBatch(conn, exceptions)
	}
	elapsed := time.Since(start)
	fmt.Printf("[COMPLETE] Processed %d lines. Flow: %d, Alarm: %d, Exception: %d\n", eventCount, flowCount, alarmCount, exceptionCount)
	fmt.Printf("[COMPLETE] Total time: %s.\n", elapsed)
}

func ts() string { return time.Now().Format("2006-01-02 15:04:05") }

func mapFlowRow(source map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(source, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "sourceDeviceType" && k != "gradeId" && k != "transactionVolume" &&
			k != "transactionTime" && k != "transactionPeakFlow" && k != "meterFlowRates" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		asString(source["messageId"]),                // VARCHAR(64)
		asInt64(payload["pumpLocalId"]),              // BIGINT
		asInt64(source["i360siteId"]),                // BIGINT
		asString(payload["sourceDeviceType"]),        // VARCHAR(10)
		asIntPointer(payload["gradeId"]),             // INTEGER
		asIntPointer(payload["transactionVolume"]),   // INTEGER
		asIntPointer(payload["transactionTime"]),     // INTEGER
		asIntPointer(payload["transactionPeakFlow"]), // INTEGER
		asJSONB(payload["meterFlowRates"]),           // JSONB
		asPgTime(source["publishedTimestampUTC"]),    // TIMESTAMPTZ
		asJSONB(addInfo),                             // JSONB
		true, nowTime, nowTime, nil,                  // BOOLEAN, TIMESTAMPs
	}
}

func mapAlarmRow(source map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(source, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "alarmCategory" && k != "alarmType" && k != "alarmState" &&
			k != "alarmTimestamp" && k != "recommendedAction" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		asString(source["messageId"]),             // VARCHAR(64)
		asInt64(payload["pumpLocalId"]),           // BIGINT
		asInt64(source["i360siteId"]),             // BIGINT
		asString(payload["alarmCategory"]),        // VARCHAR(32)
		asString(payload["alarmType"]),            // VARCHAR(64)
		asString(payload["alarmState"]),           // VARCHAR(16)
		asPgTime(payload["alarmTimestamp"]),       // TIMESTAMPTZ
		asString(payload["recommendedAction"]),    // VARCHAR(128)
		asPgTime(source["publishedTimestampUTC"]), // TIMESTAMPTZ
		asJSONB(addInfo),                          // JSONB
		true, nowTime, nowTime, nil,               // BOOLEAN, TIMESTAMPs
	}
}

func mapExceptionRow(source map[string]interface{}, nowTime time.Time) []interface{} {
	payload := getMap(source, "payload")
	addInfo := make(map[string]interface{})
	for k, v := range payload {
		if k != "pumpLocalId" && k != "exceptionCategory" && k != "exceptionType" && k != "exceptionTimestamp" {
			addInfo[k] = v
		}
	}
	return []interface{}{
		asString(source["messageId"]),             // VARCHAR(64)
		asInt64(payload["pumpLocalId"]),           // BIGINT
		asInt64(source["i360siteId"]),             // BIGINT
		asString(payload["exceptionCategory"]),    // VARCHAR(64)
		asString(payload["exceptionType"]),        // VARCHAR(64)
		asPgTime(payload["exceptionTimestamp"]),   // TIMESTAMPTZ
		asPgTime(source["publishedTimestampUTC"]), // TIMESTAMPTZ
		asJSONB(addInfo),                          // JSONB
		true, nowTime, nowTime, nil,               // BOOLEAN, TIMESTAMPs
	}
}

func insertFlowBatch(conn *pgx.Conn, rows [][]interface{}) {
	for i, row := range rows {
		if len(row) != 15 {
			fmt.Printf("[DEBUG] Flow row %d has length %d: %v\n", i, len(row), row)
		}
	}
	_, err := conn.CopyFrom(
		context.Background(),
		pgx.Identifier{"dispenser_flow_events"},
		[]string{"message_id", "local_id", "site_id", "source_device_type", "grade_id", "transaction_volume",
			"transaction_time", "transaction_peak_flow", "meter_flow_rates", "published_timestamp_utc",
			"additional_info", "is_active", "created_at", "updated_at", "deleted_at"},
		pgx.CopyFromRows(rows))
	if err != nil {
		fmt.Printf("[ERROR] Flow COPY: %v\n", err)
	}
}
func insertAlarmBatch(conn *pgx.Conn, rows [][]interface{}) {
	for i, row := range rows {
		if len(row) != 14 {
			fmt.Printf("[DEBUG] Alarm row %d has length %d: %v\n", i, len(row), row)
		}
	}
	_, err := conn.CopyFrom(
		context.Background(),
		pgx.Identifier{"dispenser_alarm_events"},
		[]string{"message_id", "local_id", "site_id", "alarm_category", "alarm_type", "alarm_state",
			"alarm_timestamp", "recommended_action", "published_timestamp_utc",
			"additional_info", "is_active", "created_at", "updated_at", "deleted_at"},
		pgx.CopyFromRows(rows))
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return
		}
		fmt.Printf("[ERROR] Alarm COPY: %v\n", err)
	}
}
func insertExceptionBatch(conn *pgx.Conn, rows [][]interface{}) {
	for i, row := range rows {
		if len(row) != 12 {
			fmt.Printf("[DEBUG] Exception row %d has length %d: %v\n", i, len(row), row)
		}
	}
	_, err := conn.CopyFrom(
		context.Background(),
		pgx.Identifier{"dispenser_exception_events"},
		[]string{"message_id", "local_id", "site_id", "exception_category", "exception_type",
			"exception_timestamp", "published_timestamp_utc", "additional_info",
			"is_active", "created_at", "updated_at", "deleted_at"},
		pgx.CopyFromRows(rows))
	if err != nil {
		fmt.Printf("[ERROR] Exception COPY: %v\n", err)
	}
}
func getMap(doc map[string]interface{}, field string) map[string]interface{} {
	m, _ := doc[field].(map[string]interface{})
	return m
}
func asString(val interface{}) string {
	if val == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", val))
}
func asInt64(val interface{}) interface{} {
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
func asIntPointer(val interface{}) interface{} {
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
func asPgTime(val interface{}) interface{} {
	if s, ok := val.(string); ok && s != "" {
		// Try most common RFC3339
		t, err := time.Parse(time.RFC3339, s)
		if err == nil {
			return t
		}
		// Try common variants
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
func asJSONB(val interface{}) pgtype.JSONB {
	var jb pgtype.JSONB
	if val == nil {
		jb.Set([]byte("{}"))
		return jb
	}
	b, _ := json.Marshal(val)
	jb.Set(b)
	return jb
}
