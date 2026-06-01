package main

import (
	"context"
	"encoding/json"
	"fmt"
	"jfsentrytech/commons"
	"jfsentrytech/models/salesforce"
	vorexModels "jfsentrytech/models/vorex"
	"jfsentrytech/shared"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/elastic/go-elasticsearch/v8/esutil"
	"github.com/sirupsen/logrus"
)

func createBaseQuery() map[string]interface{} {
	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": "now-20d",
								"lt":  "now",
							},
						},
					},
					{
						"exists": map[string]interface{}{
							"field": "account_str",
						},
					},
					{
						"range": map[string]interface{}{
							"created_date_time": map[string]interface{}{
								"gt": "2024-11-14T00:00:00Z",
							},
						},
					},
				},
				"must_not": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"account_str": "",
						},
					},
					{
						"term": map[string]interface{}{
							"order_type": "Commissioning",
						},
					},
				},
			},
		},
		"sort": []map[string]interface{}{
			{"@timestamp": "asc"},
		},
	}
}

func performSearch(elastic *commons.Elastic, baseQuery map[string]interface{}, searchAfter []interface{}) (*ElasticSearchResult, error) {
	if searchAfter != nil {
		baseQuery["search_after"] = searchAfter
	}

	res, err := elastic.Client.Search(
		elastic.Client.Search.WithContext(context.Background()),
		elastic.Client.Search.WithIndex(SalesforceWorkOrdersIndex),
		elastic.Client.Search.WithBody(esutil.NewJSONReader(baseQuery)),
		elastic.Client.Search.WithSize(BatchSize),
		elastic.Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("error while fetching workorders from elastic: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, handleElasticError(res)
	}

	var result ElasticSearchResult
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error parsing the response body: %w", err)
	}

	return &result, nil
}

func handleElasticError(res *esapi.Response) error {
	var e map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
		return fmt.Errorf("error parsing error response: %w", err)
	}
	return fmt.Errorf("[%s] %s: %s",
		res.Status(),
		e["error"].(map[string]interface{})["type"],
		e["error"].(map[string]interface{})["reason"],
	)
}

func prepareTicketRequest(workOrder salesforce.ElasticWorkOrderDocument) vorexModels.TicketRequest {
	var createTicketReqest vorexModels.TicketRequest
	createTicketReqest.Title = workOrder.WorkOrderNumber + " - " + workOrder.Subject
	createTicketReqest.Details = workOrder.ProblemSummary
	createTicketReqest.AccountId = getAccountId(workOrder.AccountName, vorex)
	createTicketReqest.LocationId = getLocationIdByName(workOrder.SiteName, createTicketReqest.AccountId, vorex)
	createTicketReqest.QueueId = getQueueId(workOrder.AccountName, vorex)
	createTicketReqest.TypeId = getTicketTypeId(workOrder.OrderType, vorex)

	var priority = getPriorityName(workOrder.Priority, workOrder.CreatedDateTime)
	createTicketReqest.SLAId = getSLAId(priority, vorex)
	createTicketReqest.PriorityId = getPriorityId(priority, vorex)
	createTicketReqest.AssigneeId = getAssigneeId(vorex.GetAssignee(), vorex)
	createTicketReqest.StatusId = getStatusId(workOrder.OrderStatus, vorex)
	createTicketReqest.OpenDate = workOrder.CreatedDateTime
	createTicketReqest.DueDate = getDueDate(workOrder.ResponseDueDateTime, priority, workOrder.CreatedDateTime)
	createTicketReqest.SourceId = 8 //Others

	var customFields []vorexModels.CustomFieldData

	addCustomFieldText("Work Order Number", workOrder.WorkOrderNumber, &customFields)
	addCustomFieldText("PO Number", workOrder.PONumber, &customFields)
	addCustomFieldText("Subject", workOrder.Subject, &customFields)
	addCustomFieldSelectWithTextMatch("Branch", workOrder.Territory, &customFields)
	if workOrder.PrimaryTechName != "" {
		var technicianName = formatName(workOrder.PrimaryTechName)
		if !addCustomFieldSelectWithFuzzyTextMatch("Technician", technicianName, &customFields) {
			addCustomFieldText("Technician (Missing from Master List)", technicianName, &customFields)
		}
	}
	addCustomFieldText("Dispatch SOW", workOrder.ProblemSummary, &customFields)
	addCustomFieldText("Technician Comments", workOrder.WorkPerformed, &customFields)
	addCustomFieldSelectWithTextMatch("Warranty Call?", workOrder.WarrantyWorkOrder, &customFields)
	addCustomFieldText("Invoice Number", workOrder.InvoiceNumber, &customFields)
	if workOrder.InvoiceAmount > 0 {
		addCustomFieldText("Invoiced Amount", fmt.Sprintf("%f", workOrder.InvoiceAmount), &customFields)
	}
	if !addCustomFieldSelectWithTextMatch("Order Type", workOrder.OrderType, &customFields) {
		addCustomFieldSelectWithTextMatch("Order Type", "Break/Fix", &customFields)
	}

	addCustomFieldSelectWithSuffixMatch("Fault", workOrder.Fault, &customFields)
	addCustomFieldSelectWithSuffixMatch("Remedy", workOrder.HowFixed, &customFields)
	addCustomFieldSelectWithSuffixMatch("Cause", workOrder.RootCause, &customFields)

	createTicketReqest.CustomFieldsData = customFields

	return createTicketReqest
}

type CustomField struct {
	Id       int
	DataType int
}

func addCustomFieldText(name string, data string, customFields *[]vorexModels.CustomFieldData) {
	if data != "" {
		var customField vorexModels.CustomFieldData
		customField.CustomFieldId = getCustomFieldId(name, vorex)
		customField.Data = data
		customField.Id = 22
		*customFields = append(*customFields, customField)
	}
}

func addCustomFieldSelectWithTextMatch(name string, data string, customFields *[]vorexModels.CustomFieldData) bool {
	return addCustomFieldSelect(name, data, customFields, false, false)
}

func addCustomFieldSelectWithFuzzyTextMatch(name string, data string, customFields *[]vorexModels.CustomFieldData) bool {
	return addCustomFieldSelect(name, data, customFields, true, false)
}

func addCustomFieldSelectWithSuffixMatch(name string, data string, customFields *[]vorexModels.CustomFieldData) bool {
	return addCustomFieldSelect(name, data, customFields, false, true)
}

func addCustomFieldSelect(name string, data string, customFields *[]vorexModels.CustomFieldData, fuzzy bool, indexOf bool) bool {
	var added = false
	if data != "" {
		var customField vorexModels.CustomFieldData
		customField.CustomFieldId = getCustomFieldId(name, vorex)
		var optionId = getCustomFieldOptionId(name, data, fuzzy, indexOf, vorex)
		if optionId > 0 {
			customField.SettingsId = optionId
			customField.Id = 22
			*customFields = append(*customFields, customField)
			added = true
		}
	}
	return added
}

func getCustomFieldId(customFieldName string, vorex *commons.Vorex) int {
	var result int
	customFields, err := vorex.GetCustomFields()
	if err == nil {
		for _, customField := range *customFields {
			if customField.Name == customFieldName {
				result = customField.Id
				break
			}
		}
	}
	return result
}

func getCustomFieldOptionId(customFieldName, optionName string, fuzzy, indexOf bool, vorex *commons.Vorex) int {
	customFields, err := vorex.GetCustomFields()
	if err != nil {
		return 0
	}

	for _, field := range *customFields {
		if field.Name != customFieldName {
			continue
		}

		for _, setting := range field.Settings {
			if isMatchingOption(setting.Name, optionName, fuzzy, indexOf) {
				return setting.Id
			}
		}
		break
	}

	return 0
}

func isMatchingOption(settingName, optionName string, fuzzy, indexOf bool) bool {
	return settingName == optionName ||
		(fuzzy && shared.AreMatching(settingName, optionName)) ||
		(indexOf && strings.HasSuffix(settingName, optionName))
}

func postTicket(workOrder salesforce.ElasticWorkOrderDocument) {
	ticketRequest := prepareTicketRequest(workOrder)

	logger.Infof("ticket request: work_order: %s, title: %s", workOrder.WorkOrderNumber, ticketRequest.Title)

	if ticketRequest.LocationId > 0 && ticketRequest.AccountId > 0 {

		var ticketDetails *vorexModels.TicketDetails
		var err error

		if shared.IsFieldEmptyOrMissing(workOrder, "VorexId") {
			ticketDetails, err = vorex.CreateTicket(ticketRequest)
		} else {
			ticketDetails, err = vorex.UpdateTicket(workOrder.VorexId, ticketRequest)
		}

		if err != nil {
			logger.ErrorWithFields(logrus.Fields{
				"work_order": workOrder.WorkOrderNumber,
				"ticket_id":  ticketRequest.Title,
				"error":      err,
			}, "exception while creating ticket")
		} else {
			logger.Infof("ticket response: ticket_id: %d, work_order: %s", ticketDetails.Id, workOrder.WorkOrderNumber)

			data := map[string]interface{}{
				"vorex_id": ticketDetails.Id,
			}
			err = elastic.UpdateDocument(SalesforceWorkOrdersIndex, workOrder.ID, data)
			if err != nil {
				logger.ErrorWithFields(logrus.Fields{
					"work_order": workOrder.WorkOrderNumber,
					"vorex_id":   ticketDetails.Id,
					"error":      err,
				}, "exception while updating vorex_ticket_id in elastic")
			}
		}
	} else {
		logger.WithFields(logrus.Fields{
			"work_order":    workOrder.WorkOrderNumber,
			"account_id":    ticketRequest.AccountId,
			"account_name":  workOrder.AccountName,
			"location_id":   ticketRequest.LocationId,
			"location_name": workOrder.SiteName,
		}).Error("invalid account or location id")
	}
}

func updateSearchAfter(result *ElasticSearchResult) []interface{} {
	lastHit := result.Hits.Hits[len(result.Hits.Hits)-1]
	return lastHit.Sort
}

func getAccountId(accountName string, vorex *commons.Vorex) int {
	var accountId int
	accounts, err := vorex.GetAccounts()
	if err == nil {
		for _, account := range *accounts {
			if account.AccountType == "Client" && account.AccountName == accountName {
				accountId = account.Id
			}
		}
	}
	return accountId
}

func getQueueId(accountName string, vorex *commons.Vorex) int {
	var queueId int
	queues, err := vorex.GetQueues()
	if err == nil {
		for _, queue := range *queues {
			if queue.Name == accountName {
				queueId = queue.Id
			}
		}
	}
	return queueId
}

func getLocationIdByName(locationName string, accountId int, vorex *commons.Vorex) int {
	var result int
	locations, err := vorex.GetLocations(accountId)
	if err == nil {
		for _, location := range *locations {
			if location.Name == locationName {
				result = location.Id
				break
			}
		}
	}
	return result
}

func getTicketTypeId(orderType string, vorex *commons.Vorex) int {
	var result int
	var typeName = "Request from Client"
	if orderType == "JFSentryTech" {
		typeName = "Intelligent Notification"
	}
	ticketTypes, err := vorex.GetTicketTypes()
	if err == nil {
		for _, ticketType := range *ticketTypes {
			if ticketType.Name == typeName {
				result = ticketType.Id
				break
			}
		}
	}
	return result
}

func getAssigneeId(emailAddress string, vorex *commons.Vorex) int {
	var result int
	assignees, err := vorex.GetAssignees()
	if err == nil {
		for _, assignee := range *assignees {
			if assignee.EmailAddress == emailAddress {
				result = assignee.Id
				break
			}
		}
	}
	return result
}

func getPriorityName(priority string, createDate time.Time) string {
	if priority == "" {
		priority = calculatePriority(createDate)
	}
	return priority
}

func getSLAId(priority string, vorex *commons.Vorex) int {
	var result int
	slas, err := vorex.GetSLAs()
	if err == nil {
		for _, sla := range *slas {
			if sla.Name == priority {
				result = sla.Id
				break
			}
		}
	}
	return result
}

func getPriorityId(priority string, vorex *commons.Vorex) int {
	var result int
	priorities, err := vorex.GetPriorities()
	if err == nil {
		for _, prty := range *priorities {
			if prty.Name == priority {
				result = prty.Id
				break
			}
		}
	}
	return result
}

func getStatusId(orderStatus string, vorex *commons.Vorex) int {
	var result int
	statuses, err := vorex.GetStatuses()
	if err == nil {
		for _, status := range *statuses {
			if status.Name == orderStatus {
				result = status.Id
				break
			}
		}
	}
	return result
}

func calculatePriority(createDate time.Time) string {
	now := time.Now()
	duration := now.Sub(createDate)

	if duration <= 4*time.Hour {
		return "Priority 1"
	}

	businessHours := 0
	currentDate := createDate
	for currentDate.Before(now) {
		if currentDate.Weekday() != time.Saturday && currentDate.Weekday() != time.Sunday {
			businessHours += 24
		}
		currentDate = currentDate.Add(24 * time.Hour)
	}

	switch {
	case businessHours <= 24:
		return "Priority 2"
	case businessHours <= 48:
		return "Priority 3"
	case businessHours <= 72:
		return "Priority 4"
	case businessHours <= 7*24:
		return "Priority 5"
	case businessHours <= 14*24:
		return "Priority 6"
	case businessHours <= 30*24:
		return "Priority 7"
	default:
		return "Priority 2"
	}
}

func getDueDate(dueDate time.Time, priority string, createDate time.Time) time.Time {
	if dueDate.Year() == 0001 {
		dueDate = calculateDueDate(priority, createDate)
	}
	return dueDate
}

func calculateDueDate(priority string, createDate time.Time) time.Time {
	switch strings.TrimSpace(strings.ToLower(priority)) {
	case "priority 1":
		return createDate.Add(4 * time.Hour)
	case "priority 2":
		return addBusinessHours(createDate, 24)
	case "priority 3":
		return addBusinessHours(createDate, 48)
	case "priority 4":
		return addBusinessHours(createDate, 72)
	case "priority 5":
		return addBusinessHours(createDate, 7*24)
	case "priority 6":
		return addBusinessHours(createDate, 14*24)
	case "priority 7":
		return addBusinessHours(createDate, 30*24)
	default:
		return createDate
	}
}

func addBusinessHours(start time.Time, hours int) time.Time {
	end := start
	for hours > 0 {
		end = end.Add(24 * time.Hour)
		if end.Weekday() != time.Saturday && end.Weekday() != time.Sunday {
			hours -= 24
		}
	}
	return end
}

func formatName(name string) string {
	name = strings.TrimSpace(name)

	parts := strings.Fields(name)

	if len(parts) < 2 {
		return name
	}

	lastName := parts[len(parts)-1]
	firstName := strings.Join(parts[:len(parts)-1], " ")

	lastName = strings.ToLower(lastName)
	firstName = strings.ToLower(firstName)

	return lastName + ", " + firstName
}
