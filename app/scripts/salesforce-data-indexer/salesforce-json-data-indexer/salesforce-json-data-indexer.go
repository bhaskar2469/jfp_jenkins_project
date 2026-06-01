package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	"jfsentrytech/models/salesforce"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

const SALESFORCE_WORK_ORDERS_INDEX = "salesforce_work_orders"

var (
	config            *commons.Config
	logger            *commons.Logger
	elastic           *commons.Elastic
	jsonDirectoryPath *string
)

type ProcessResult struct {
	fileName          string
	workOrderDocument salesforce.JsonWorkOrderDocument
	err               error
}

type IndexResult struct {
	fileName string
	success  bool
	err      error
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

	jsonDirectoryPath = flag.String("json_directory", "", "Directory path which contains json files")

	flag.Parse()

	if *logFilePath == "" || *configFile == "" || *jsonDirectoryPath == "" {
		log.Fatal("Error: Please Provide Required Arguments")
		flag.Usage()
		os.Exit(1)
	}

	config, err = commons.GetConfig(*configFile)
	if err != nil {
		log.Fatalf("Error Initializing Config: %v", err)
		panic(err)
	}

	elastic, err = commons.GetElastic(config.ElasticConfig)
	if err != nil {
		log.Fatalf("Error Initializing ElasticSearch: %v", err)
		panic(err)
	}

	llogLevel, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		log.Fatalf("Error Parsing Log Level: %v", err)
		panic(err)
	}

	logger = commons.GetLogger(*logFilePath, llogLevel)
}

func execute() {
	files, err := readFiles(*jsonDirectoryPath)
	if err != nil {
		logger.Fatalf("error reading input directory: %s", err)
	}
	processResults := processFiles(files)
	indexResults := indexDocuments(processResults)
	handleResults(indexResults)
}

func readFiles(dirPath string) ([]os.DirEntry, error) {
	allFiles, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	var jsonFiles []os.DirEntry
	for _, file := range allFiles {
		if filepath.Ext(file.Name()) == ".json" {
			jsonFiles = append(jsonFiles, file)
		}
	}

	sort.Slice(jsonFiles, func(i, j int) bool {
		tsi := parseTimestamp(jsonFiles[i].Name())
		tsj := parseTimestamp(jsonFiles[j].Name())
		return tsi.Before(tsj)
	})

	return jsonFiles, nil
}

func processFiles(files []os.DirEntry) []ProcessResult {
	var results []ProcessResult

	for _, file := range files {
		filePath := filepath.Join(*jsonDirectoryPath, file.Name())
		workOrderDocument, err := processFile(filePath, file.Name())
		results = append(results, ProcessResult{file.Name(), *workOrderDocument, err})
	}

	return results
}

func processFile(filePath string, fileName string) (*salesforce.JsonWorkOrderDocument, error) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	var workOrder salesforce.JsonWorkOrder
	var workOrderFile salesforce.JsonWorkOrderFile

	err = json.Unmarshal(fileContent, &workOrderFile)
	if err != nil || (reflect.DeepEqual(workOrderFile.WorkOrder, salesforce.JsonWorkOrder{})) {
		err = json.Unmarshal(fileContent, &workOrder)
		if err != nil {
			return nil, fmt.Errorf("error unmarshaling JSON: %w", err)
		}
	} else {
		workOrder = workOrderFile.WorkOrder
	}

	timestamp := parseTimestamp(fileName)

	workOrderDocument := workOrder.ToDocument(timestamp)

	return &workOrderDocument, nil
}

func indexDocuments(processResults []ProcessResult) []IndexResult {
	var indexResults []IndexResult

	var bulkBuilder strings.Builder
	for _, processResult := range processResults {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": SALESFORCE_WORK_ORDERS_INDEX,
				"_id":    processResult.workOrderDocument.ID,
			},
		}
		metaBytes, err := json.Marshal(meta)
		if err != nil {
			indexResults = append(indexResults, IndexResult{processResult.fileName, false, err})
			continue
		} else {
			bulkBuilder.Write(metaBytes)
			bulkBuilder.WriteString("\n")
		}

		doc, err := json.Marshal(processResult.workOrderDocument)
		if err != nil {
			indexResults = append(indexResults, IndexResult{processResult.fileName, false, err})
			continue
		} else {
			bulkBuilder.Write(doc)
			bulkBuilder.WriteString("\n")
		}

		indexResults = append(indexResults, IndexResult{processResult.fileName, true, err})
	}

	res, err := elastic.Client.Bulk(strings.NewReader(bulkBuilder.String()))
	if err != nil || res.IsError() {
		for i := range indexResults {
			indexResults[i].success = false
		}
		if res != nil {
			defer res.Body.Close()
		}
	}

	return indexResults
}

func handleResults(results []IndexResult) {
	for _, result := range results {
		logResult(result)
		moveFile(result)
	}
}

func logResult(result IndexResult) {
	if result.err != nil {
		logger.Errorf("error processing file %s: %s", result.fileName, result.err)
	}
	if result.success {
		logger.Infof("successfully processed file %s", result.fileName)
	}
}

func moveFile(result IndexResult) {
	var destDir string
	if result.success {
		destDir = filepath.Join(*jsonDirectoryPath, "processed")
	} else {
		destDir = filepath.Join(*jsonDirectoryPath, "failed")
	}
	filePath := filepath.Join(*jsonDirectoryPath, result.fileName)
	destPath := filepath.Join(destDir, result.fileName)
	err := os.Rename(filePath, destPath)
	if err != nil {
		logger.Errorf("error moving file %s: %s", result.fileName, err)
	}
}

func parseTimestamp(filename string) time.Time {
	filename = trimWorkOrder(filename)
	if ts, err := time.Parse("2006-01-02T15_04_05.9999999Z.json", filename); err == nil {
		return ts
	}
	return time.Now()
}

func trimWorkOrder(filename string) string {
	spaceIndex := strings.Index(filename, " ")
	if spaceIndex != -1 {
		return filename[spaceIndex+1:]
	}
	return filename
}
