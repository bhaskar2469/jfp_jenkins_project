package salesforce

import (
	"encoding/json"
	"jfsentrytech/shared"
	"time"
)

type JsonWorkOrderFile struct {
	WorkOrder JsonWorkOrder `json:"work order"`
}

type JsonWorkOrder struct {
	ID                     string                  `json:"Id"`
	WorkOrderNumber        string                  `json:"Name"`
	OrderType              string                  `json:"SVMXC__Order_Type__c"`
	OrderStatus            string                  `json:"SVMXC__Order_Status__c"`
	Priority               string                  `json:"SVMXC__Priority__c"`
	Subject                string                  `json:"SM_Catalyst_Subject__c"`
	ProblemSummary         string                  `json:"SVMX_MD_Problem_Summary__c"`
	Fault                  string                  `json:"SVMXC__Symptom__c"`
	RootCause              string                  `json:"SVMXC__Root_Cause__c"`
	HowFixed               string                  `json:"SVMXC__How_Fixed__c"`
	WorkPerformed          string                  `json:"SVMXC__Work_Performed__c"`
	CaseNumber             string                  `json:"SR_Case__c"`
	PONumber               string                  `json:"PO_Number__c"`
	CustomerID             string                  `json:"Location_customer_Number"`
	BillToAccountType      string                  `json:"Bill_to_Account_Type__c"`
	BillToNavisionID       string                  `json:"Bill_To_Navision_Id__c"`
	ServiceTeam            string                  `json:"Assigned_Service_Team__c"`
	PrimaryTechName        string                  `json:"Primary_Technician_Name__c"`
	Territory              string                  `json:"Territory__c"`
	Location               string                  `json:"Location_Name__c"`
	Latitude               *shared.JsonCustomFloat `json:"Site_Latitude__c"`
	Longitude              *shared.JsonCustomFloat `json:"Site_Longitude__c"`
	WarrantyWorkOrder      string                  `json:"Warranty_Work_Order__c"`
	PartsOnlyWarranty      string                  `json:"Parts_Only_Warranty__c"`
	NotToExceedAmount      *shared.JsonCustomFloat `json:"Not_to_Exceed_Amount__c"`
	ReadyToInvoice         string                  `json:"SM_Catalyst_Ready_to_Invoice__c"`
	BillingTeamStatus      string                  `json:"Billing_Team_Status__c"`
	BillingRejectionReason string                  `json:"Billing_Rejection_Reason__c"`
	NonBillableReason      string                  `json:"Non_Billable_Reason__c"`
	RejectedForCorrection  string                  `json:"Rejected_for_Technician_Correction__c"`
	RevisitReason          string                  `json:"SM_Catalyst_Revisit_Reason__c"`
	CanceledReason         string                  `json:"SM_Catalyst_Canceled_Reason__c"`
	CreatedDateTime        *shared.JsonCustomTime  `json:"Created_Date_Time__c"`
	ScheduledDateTime      *shared.JsonCustomTime  `json:"SVMXC__Scheduled_Date_Time__c"`
	PreviousScheduledDate  *shared.JsonCustomTime  `json:"SVMXC__Previous_Scheduled_Date_Time__c"`
	ResponseDueDateTime    *shared.JsonCustomTime  `json:"SVMXC__Onsite_Response_Customer_By__c"`
	TravelStartDateTime    *shared.JsonCustomTime  `json:"Start_Travel_DateTime__c"`
	WorkStartDateTime      *shared.JsonCustomTime  `json:"Start_Work_DateTime__c"`
	AcknowledgedDateTime   *shared.JsonCustomTime  `json:"SVMXC__Acknowledged_By_Technician_Date_Time__c"`
	AcknowledgedDateTime2  *shared.JsonCustomTime  `json:"First_Acknowledged_by_Technician_Date_Ti__c"`
	CanceledDateTime       *shared.JsonCustomTime  `json:"SVMXC__Canceled_Date_Time__c"`
	RevisitResolutionDue   *shared.JsonCustomTime  `json:"Revisit_Resolution_Due__c"`
	BillingQueueTime       *shared.JsonCustomTime  `json:"Time_Entered_Billing_Queue__c"`
	InvoiceDate            *shared.JsonCustomTime  `json:"Posted_Service_Invoice_Date__c"`
	InvoiceNumber          string                  `json:"Posted_Service_Invoice_No__c"`
	InvoiceAmount          *shared.JsonCustomFloat `json:"Posted_Service_Invoice_Amount__c"`
	TotalExcludingLabor    *shared.JsonCustomFloat `json:"WO_total_excl_Quo_Labor__c"`
	PartsCount             *shared.JsonCustomInt   `json:"WOL_Parts_Count__c"`
	TripChargeCount        *shared.JsonCustomInt   `json:"Count_of_trip_charge_lines__c"`
	RevisitCount           *shared.JsonCustomInt   `json:"Revisit_Required_Count__c"`
	ModifiedInPBTCount     *shared.JsonCustomInt   `json:"Number_of_times_modified_while_in_PBT__c"`
	ResponseTimeMet        *shared.JsonCustomBool  `json:"response_time_met__c"`
	CreatedViaAPI          *shared.JsonCustomBool  `json:"Created_via_API__c"`
	IntelligentDispatch    *shared.JsonCustomBool  `json:"SentryTech_intelligent_dispatch__c"`
	WorkOrderLines         []JsonWorkOrderLine     `json:"-"`
}

func (s *JsonWorkOrder) UnmarshalJSON(data []byte) error {
	type Alias JsonWorkOrder
	aux := &struct {
		WorkOrderLines1 []JsonWorkOrderLine `json:"Work Order Lines"`
		WorkOrderLines2 []JsonWorkOrderLine `json:"Lines"`
		*Alias
	}{
		Alias: (*Alias)(s),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if len(aux.WorkOrderLines1) > 0 {
		s.WorkOrderLines = aux.WorkOrderLines1
	} else {
		s.WorkOrderLines = aux.WorkOrderLines2
	}

	return nil
}

func (wo *JsonWorkOrder) ToDocument(timestamp time.Time) JsonWorkOrderDocument {
	wod := JsonWorkOrderDocument{
		ID:                     wo.ID,
		WorkOrderNumber:        wo.WorkOrderNumber,
		OrderType:              wo.OrderType,
		OrderStatus:            wo.OrderStatus,
		Priority:               wo.Priority,
		Subject:                wo.Subject,
		ProblemSummary:         wo.ProblemSummary,
		Fault:                  wo.Fault,
		RootCause:              wo.RootCause,
		HowFixed:               wo.HowFixed,
		WorkPerformed:          wo.WorkPerformed,
		CaseNumber:             wo.CaseNumber,
		PONumber:               wo.PONumber,
		CustomerID:             wo.CustomerID,
		BillToAccountType:      wo.BillToAccountType,
		BillToNavisionID:       wo.BillToNavisionID,
		ServiceTeam:            wo.ServiceTeam,
		PrimaryTechName:        wo.PrimaryTechName,
		Territory:              wo.Territory,
		Location:               wo.Location,
		Latitude:               wo.Latitude,
		Longitude:              wo.Longitude,
		WarrantyWorkOrder:      wo.WarrantyWorkOrder,
		PartsOnlyWarranty:      wo.PartsOnlyWarranty,
		NotToExceedAmount:      wo.NotToExceedAmount,
		ReadyToInvoice:         wo.ReadyToInvoice,
		BillingTeamStatus:      wo.BillingTeamStatus,
		BillingRejectionReason: wo.BillingRejectionReason,
		NonBillableReason:      wo.NonBillableReason,
		RejectedForCorrection:  wo.RejectedForCorrection,
		RevisitReason:          wo.RevisitReason,
		CanceledReason:         wo.CanceledReason,
		CreatedDateTime:        wo.CreatedDateTime,
		ScheduledDateTime:      wo.ScheduledDateTime,
		PreviousScheduledDate:  wo.PreviousScheduledDate,
		ResponseDueDateTime:    wo.ResponseDueDateTime,
		TravelStartDateTime:    wo.TravelStartDateTime,
		WorkStartDateTime:      wo.WorkStartDateTime,
		AcknowledgedDateTime:   wo.AcknowledgedDateTime,
		AcknowledgedDateTime2:  wo.AcknowledgedDateTime2,
		CanceledDateTime:       wo.CanceledDateTime,
		RevisitResolutionDue:   wo.RevisitResolutionDue,
		BillingQueueTime:       wo.BillingQueueTime,
		InvoiceDate:            wo.InvoiceDate,
		InvoiceNumber:          wo.InvoiceNumber,
		InvoiceAmount:          wo.InvoiceAmount,
		TotalExcludingLabor:    wo.TotalExcludingLabor,
		PartsCount:             wo.PartsCount,
		TripChargeCount:        wo.TripChargeCount,
		RevisitCount:           wo.RevisitCount,
		ModifiedInPBTCount:     wo.ModifiedInPBTCount,
		ResponseTimeMet:        wo.ResponseTimeMet,
		CreatedViaAPI:          wo.CreatedViaAPI,
		IntelligentDispatch:    wo.IntelligentDispatch,
		Timestamp:              timestamp,
		Source:                 "json",
	}

	var workOrderLineDocuments []JsonWorkOrderLineDocument
	for _, wol := range wo.WorkOrderLines {
		workOrderLineDocuments = append(workOrderLineDocuments, wol.ToDocument())
	}

	wod.WorkOrderLines = workOrderLineDocuments

	return wod
}

type JsonWorkOrderLine struct {
	ID                   string                  `json:"Id"`
	Name                 string                  `json:"Name"`
	LineStatus           string                  `json:"SVMXC__Line_Status__c"`
	ActivityType         string                  `json:"SVMXC__Activity_Type__c"`
	GroupMember          string                  `json:"SVMXC__Group_Member__c"`
	PartName             string                  `json:"Part_Name__c"`
	ProductDescription   string                  `json:"Product_Description__c"`
	ConsumedFromLocation string                  `json:"SVMXC__Consumed_From_Location__c"`
	ActualQuantity       *shared.JsonCustomFloat `json:"SVMXC__Actual_Quantity2__c"`
	ActualPrice          *shared.JsonCustomFloat `json:"SVMXC__Actual_Price2__c"`
	TotalPrice           *shared.JsonCustomFloat `json:"SVMXC__Total_Line_Price__c"`
	Cost                 *shared.JsonCustomFloat `json:"JF_Cost__c"`
	StartDateTime        *shared.JsonCustomTime  `json:"SVMXC__Start_Date_and_Time__c"`
	EndDateTime          *shared.JsonCustomTime  `json:"SVMXC__End_Date_and_Time__c"`
}

func (wol JsonWorkOrderLine) ToDocument() JsonWorkOrderLineDocument {
	return JsonWorkOrderLineDocument(wol)
}

type JsonWorkOrderDocument struct {
	ID                     string                      `json:"id"`
	WorkOrderNumber        string                      `json:"name"`
	OrderType              string                      `json:"order_type"`
	OrderStatus            string                      `json:"order_status"`
	Priority               string                      `json:"priority"`
	Subject                string                      `json:"subject"`
	ProblemSummary         string                      `json:"problem_summary"`
	Fault                  string                      `json:"fault"`
	RootCause              string                      `json:"root_cause"`
	HowFixed               string                      `json:"how_fixed"`
	WorkPerformed          string                      `json:"work_performed"`
	CaseNumber             string                      `json:"case_number"`
	PONumber               string                      `json:"po_number"`
	CustomerID             string                      `json:"customer_id"`
	BillToAccountType      string                      `json:"bill_to_account_type"`
	BillToNavisionID       string                      `json:"bill_to_navision_id"`
	ServiceTeam            string                      `json:"service_team"`
	PrimaryTechName        string                      `json:"primary_tech_name"`
	Territory              string                      `json:"territory"`
	Location               string                      `json:"location_name"`
	Latitude               *shared.JsonCustomFloat     `json:"latitude"`
	Longitude              *shared.JsonCustomFloat     `json:"longitude"`
	WarrantyWorkOrder      string                      `json:"warranty_work_order"`
	PartsOnlyWarranty      string                      `json:"parts_only_warranty"`
	NotToExceedAmount      *shared.JsonCustomFloat     `json:"not_to_exceed_amount"`
	ReadyToInvoice         string                      `json:"ready_to_invoice"`
	BillingTeamStatus      string                      `json:"billing_team_status"`
	BillingRejectionReason string                      `json:"billing_rejection_reason"`
	NonBillableReason      string                      `json:"non_billable_reason"`
	RejectedForCorrection  string                      `json:"rejected_for_correction"`
	RevisitReason          string                      `json:"revisit_reason"`
	CanceledReason         string                      `json:"canceled_reason"`
	Timestamp              time.Time                   `json:"@timestamp"`
	CreatedDateTime        *shared.JsonCustomTime      `json:"created_date_time"`
	ScheduledDateTime      *shared.JsonCustomTime      `json:"scheduled_date_time"`
	PreviousScheduledDate  *shared.JsonCustomTime      `json:"previous_scheduled_date"`
	ResponseDueDateTime    *shared.JsonCustomTime      `json:"response_due_date_time"`
	TravelStartDateTime    *shared.JsonCustomTime      `json:"travel_start_date_time"`
	WorkStartDateTime      *shared.JsonCustomTime      `json:"work_start_date_time"`
	AcknowledgedDateTime   *shared.JsonCustomTime      `json:"acknowledged_date_time"`
	AcknowledgedDateTime2  *shared.JsonCustomTime      `json:"acknowledged_date_time_2"`
	CanceledDateTime       *shared.JsonCustomTime      `json:"canceled_date_time"`
	RevisitResolutionDue   *shared.JsonCustomTime      `json:"revisit_resolution_due"`
	BillingQueueTime       *shared.JsonCustomTime      `json:"billing_queue_time"`
	InvoiceDate            *shared.JsonCustomTime      `json:"invoice_date"`
	InvoiceNumber          string                      `json:"invoice_number"`
	InvoiceAmount          *shared.JsonCustomFloat     `json:"invoice_amount"`
	TotalExcludingLabor    *shared.JsonCustomFloat     `json:"total_excluding_labor"`
	PartsCount             *shared.JsonCustomInt       `json:"parts_count"`
	TripChargeCount        *shared.JsonCustomInt       `json:"trip_charge_count"`
	RevisitCount           *shared.JsonCustomInt       `json:"revisit_count"`
	ModifiedInPBTCount     *shared.JsonCustomInt       `json:"modified_in_pbt_count"`
	ResponseTimeMet        *shared.JsonCustomBool      `json:"response_time_met"`
	CreatedViaAPI          *shared.JsonCustomBool      `json:"created_via_api"`
	IntelligentDispatch    *shared.JsonCustomBool      `json:"intelligent_dispatch"`
	WorkOrderLines         []JsonWorkOrderLineDocument `json:"work_order_lines"`
	Source                 string                      `json:"source"`
}

type JsonWorkOrderLineDocument struct {
	ID                   string                  `json:"id"`
	Name                 string                  `json:"name"`
	LineStatus           string                  `json:"line_status"`
	ActivityType         string                  `json:"activity_type"`
	GroupMember          string                  `json:"group_member"`
	PartName             string                  `json:"part_name"`
	ProductDescription   string                  `json:"product_description"`
	ConsumedFromLocation string                  `json:"consumed_from_location"`
	ActualQuantity       *shared.JsonCustomFloat `json:"actual_quantity"`
	ActualPrice          *shared.JsonCustomFloat `json:"actual_price"`
	TotalPrice           *shared.JsonCustomFloat `json:"total_price"`
	Cost                 *shared.JsonCustomFloat `json:"cost"`
	StartDateTime        *shared.JsonCustomTime  `json:"start_date_time"`
	EndDateTime          *shared.JsonCustomTime  `json:"end_date_time"`
}
