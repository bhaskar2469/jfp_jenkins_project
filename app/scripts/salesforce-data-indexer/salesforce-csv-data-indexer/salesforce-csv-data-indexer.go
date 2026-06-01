package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"io"
	"jfsentrytech/commons"
	"jfsentrytech/models/salesforce"
	"jfsentrytech/shared"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

const SALESFORCE_WORK_ORDERS_INDEX = "salesforce_work_orders"

var (
	config           *commons.Config
	logger           *commons.Logger
	elastic          *commons.Elastic
	csvDirectoryPath *string
)

type ProcessResult struct {
	fileName           string
	workOrderDocuments []salesforce.CSVWorkOrderDocument
	err                error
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

	csvDirectoryPath = flag.String("csv_directory", "", "Directory path which contains csv files")

	flag.Parse()

	if *logFilePath == "" || *configFile == "" || *csvDirectoryPath == "" {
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
	files, err := readFiles(*csvDirectoryPath)
	if err != nil {
		logger.Fatalf("error reading input directory: %s", err)
	}
	processResults := processFiles(files)
	logger.Debugf("to records obtained from files %d", len(processResults))
	indexResults := indexDocuments(processResults)
	handleResults(indexResults)

}

func readFiles(dirPath string) ([]os.DirEntry, error) {
	allFiles, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	var csvFiles []os.DirEntry
	for _, file := range allFiles {
		if filepath.Ext(file.Name()) == ".csv" {
			csvFiles = append(csvFiles, file)
		}
	}

	return csvFiles, nil
}

func processFiles(files []os.DirEntry) []ProcessResult {
	var results []ProcessResult

	for _, file := range files {

		filePath := filepath.Join(*csvDirectoryPath, file.Name())

		workOrderDocuments, err := processFile(filePath)
		if err != nil {
			logger.Fatalf("error reading csv file: %s", err)
		}

		results = append(results, ProcessResult{file.Name(), workOrderDocuments, err})
	}

	return results
}

func processFile(filePath string) ([]salesforce.CSVWorkOrderDocument, error) {
	var workOrderDocuments []salesforce.CSVWorkOrderDocument

	workOrders, err := readRecords(filePath)
	if err != nil {
		return nil, err
	}

	for _, workOrderRows := range workOrders {
		workOrderDocument, err := prepareWorkOrder(workOrderRows)
		if err != nil {
			return nil, err
		}
		workOrderDocuments = append(workOrderDocuments, workOrderDocument)
	}

	return workOrderDocuments, nil
}

func readRecords(filePath string) (map[string][]map[string]string, error) {
	reader, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	csvReader := csv.NewReader(reader)

	workOrders := make(map[string][]map[string]string)

	var header []string

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		if header == nil {
			header = record
		} else {
			workOrder := make(map[string]string)
			for i := range header {
				workOrder[header[i]] = record[i]
			}

			id := workOrder["Work Order: ID"]

			workOrders[id] = append(workOrders[id], workOrder)
		}
	}

	return workOrders, nil
}

func prepareWorkOrder(workOrderRows []map[string]string) (salesforce.CSVWorkOrderDocument, error) {
	var workOrder salesforce.CSVWorkOrder

	var workOrderLines []salesforce.CSVWorkOrderLine

	for _, workOrderRow := range workOrderRows {

		workOrder.ID = workOrderRow["Work Order: ID"]
		workOrder.WorkOrderNumber = workOrderRow["Work Order: Work Order Number"]
		workOrder.OrderType = workOrderRow["Order Type"]
		workOrder.OrderStatus = workOrderRow["Order Status"]
		workOrder.Priority = workOrderRow["SLA Priority"]
		workOrder.Subject = workOrderRow["Subject"]
		workOrder.ProblemSummary = workOrderRow["Scope Of Work/Problem Description"]
		workOrder.Fault = workOrderRow["Fault"]
		workOrder.RootCause = workOrderRow["Cause"]
		workOrder.HowFixed = workOrderRow["Remedy"]
		workOrder.WorkPerformed = workOrderRow["Work Performed"]
		workOrder.CaseNumber = workOrderRow["SR / Case / RMA #"]
		workOrder.PONumber = workOrderRow["PO Number"]
		workOrder.CustomerID = workOrderRow["Nav Customer ID"]
		workOrder.BillToNavisionID = workOrderRow["Bill To Navision Id"]
		workOrder.ServiceTeam = workOrderRow["Service Team"]
		workOrder.PrimaryTechName = workOrderRow["Technician"]
		workOrder.Territory = workOrderRow["Primary Territory"]
		workOrder.Location = workOrderRow["Location"]
		workOrder.Latitude = shared.ParseFloat(workOrderRow["Site Latitude"])
		workOrder.Longitude = shared.ParseFloat(workOrderRow["Site Longitude"])
		workOrder.WarrantyWorkOrder = workOrderRow["Warranty Work Order?"]
		workOrder.PartsOnlyWarranty = workOrderRow["Parts Only Warranty?"]
		workOrder.NotToExceedAmount = shared.ParseFloat(workOrderRow["Not to Exceed Amount"])
		workOrder.ReadyToInvoice = workOrderRow["Ready to Invoice"]
		workOrder.BillingTeamStatus = workOrderRow["Billing Team Status"]
		workOrder.BillingRejectionReason = workOrderRow["Billing Rejection Reason"]
		workOrder.NonBillableReason = workOrderRow["Non Billable Reason"]
		workOrder.RejectedForCorrection = workOrderRow["Rejected for Technician Correction"]
		workOrder.RevisitReason = workOrderRow["Revisit Reason"]
		workOrder.CanceledReason = workOrderRow["Canceled Reason"]
		workOrder.CreatedDateTime = shared.ParseDateTime(workOrderRow["Created Date/Time"])
		workOrder.ScheduledDateTime = shared.ParseDateTime(workOrderRow["Scheduled Date Time"])
		workOrder.PreviousScheduledDate = shared.ParseDateTime(workOrderRow["Previous Scheduled Date Time"])
		workOrder.ResponseDueDateTime = shared.ParseDateTime(workOrderRow["Onsite Response Customer By"])
		workOrder.TravelStartDateTime = shared.ParseDateTime(workOrderRow["Start Travel DateTime"])
		workOrder.WorkStartDateTime = shared.ParseDateTime(workOrderRow["Start Work DateTime"])
		workOrder.AcknowledgedDateTime = shared.ParseDateTime(workOrderRow["Acknowledged By Technician Date Time"])
		workOrder.AcknowledgedDateTime2 = shared.ParseDateTime(workOrderRow["First Acknowledged By Technician"])
		workOrder.CanceledDateTime = shared.ParseDateTime(workOrderRow["Canceled Date Time"])
		workOrder.RevisitResolutionDue = shared.ParseDateTime(workOrderRow["Revisit Resolution Due"])
		workOrder.BillingQueueTime = shared.ParseDateTime(workOrderRow["Time Entered Billing Queue"])
		workOrder.InvoiceDate = shared.ParseDate(workOrderRow["Posted Service Invoice Date"])
		workOrder.InvoiceNumber = workOrderRow["Posted Service Invoice No"]
		workOrder.InvoiceAmount = shared.ParseFloat(workOrderRow["Posted Service Invoice Amount"])
		workOrder.TotalExcludingLabor = shared.ParseFloat(workOrderRow["WO total excl Quo Labor"])
		workOrder.PartsCount = shared.ParseInt(workOrderRow["WOL Parts Count"])
		workOrder.TripChargeCount = shared.ParseInt(workOrderRow["Count of trip charge lines"])
		workOrder.RevisitCount = shared.ParseInt(workOrderRow["Revisit Required Count"])
		workOrder.ModifiedInPBTCount = shared.ParseInt(workOrderRow["Number of times modified while in PBT"])
		workOrder.ResponseTimeMet = workOrderRow["Response Time Met"] == "1"
		workOrder.RevisitResolutionMet = workOrderRow["Revisit Resolution Met"] == "1"
		workOrder.CreatedViaAPI = workOrderRow["Created via API"] == "1"
		workOrder.IntelligentDispatch = workOrderRow["SentryTech intelligent dispatch"] == "1"

		workOrderLines = append(workOrderLines, salesforce.CSVWorkOrderLine{
			Name:                 workOrderRow["Work Detail: Line Number"],
			LineStatus:           workOrderRow["Line Status"],
			ActivityType:         workOrderRow["Activity Type"],
			GroupMember:          workOrderRow["Group Member User Name"],
			PartName:             workOrderRow["Part Name"],
			ProductDescription:   workOrderRow["Product Description"],
			ConsumedFromLocation: workOrderRow["Consumed From Location"],
		})
	}

	workOrder.WorkOrderLines = workOrderLines

	return workOrder.ToDocument(), nil
}

func indexDocuments(processResults []ProcessResult) []IndexResult {
	var indexResults []IndexResult

	var bulkBuilder strings.Builder

	for _, processResult := range processResults {

		var errors int
		var documents bool

		for index, workOrderDocument := range processResult.workOrderDocuments {
			documents = true

			logger.Debugf("indexing record with WorkOrderId %s", workOrderDocument.ID)

			meta := map[string]interface{}{
				"index": map[string]interface{}{
					"_index": SALESFORCE_WORK_ORDERS_INDEX,
					"_id":    workOrderDocument.ID,
				},
			}
			metaBytes, err := json.Marshal(meta)
			if err != nil {
				errors++
				continue
			} else {
				bulkBuilder.Write(metaBytes)
				bulkBuilder.WriteString("\n")
			}

			doc, err := json.Marshal(workOrderDocument)
			if err != nil {
				errors++
				continue
			} else {
				bulkBuilder.Write(doc)
				bulkBuilder.WriteString("\n")
			}

			if index%500 == 0 {
				res, err := elastic.Client.Bulk(strings.NewReader(bulkBuilder.String()))
				if err != nil || res.IsError() {
					errors++
					if res != nil {
						defer res.Body.Close()
					}
				}
				bulkBuilder.Reset()
				documents = false
			}
		}

		if documents {
			res, err := elastic.Client.Bulk(strings.NewReader(bulkBuilder.String()))
			if err != nil || res.IsError() {
				errors++
				if res != nil {
					defer res.Body.Close()
				}
			}
		}

		success := errors < (10 * len(processResult.workOrderDocuments))

		indexResult := IndexResult{processResult.fileName, success, nil}

		indexResults = append(indexResults, indexResult)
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
		destDir = filepath.Join(*csvDirectoryPath, "processed")
	} else {
		destDir = filepath.Join(*csvDirectoryPath, "failed")
	}
	filePath := filepath.Join(*csvDirectoryPath, result.fileName)
	destPath := filepath.Join(destDir, result.fileName)
	err := os.Rename(filePath, destPath)
	if err != nil {
		logger.Errorf("error moving file %s: %s", result.fileName, err)
	}
}
