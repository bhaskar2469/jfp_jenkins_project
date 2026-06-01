package salesforce

import "time"

type CSVWorkOrder struct {
	ID                     string             `csv:"Work Order: ID"`
	WorkOrderNumber        string             `csv:"Work Order: Work Order Number"`
	OrderType              string             `csv:"Order Type"`
	OrderStatus            string             `csv:"Order Status"`
	Priority               string             `csv:"SLA Priority"`
	Subject                string             `csv:"Subject"`
	ProblemSummary         string             `csv:"Scope Of Work/Problem Description"`
	Fault                  string             `csv:"Fault"`
	RootCause              string             `csv:"Cause"`
	HowFixed               string             `csv:"Remedy"`
	WorkPerformed          string             `csv:"Work Performed"`
	CaseNumber             string             `csv:"SR / Case / RMA #"`
	PONumber               string             `csv:"PO Number"`
	CustomerID             string             `csv:"Nav Customer ID"`
	BillToNavisionID       string             `csv:"Bill To Navision Id"`
	ServiceTeam            string             `csv:"Service Team"`
	PrimaryTechName        string             `csv:"Technician"`
	Territory              string             `csv:"Primary Territory"`
	Location               string             `csv:"Location"`
	Latitude               float64            `csv:"Site Latitude"`
	Longitude              float64            `csv:"Site Longitude"`
	WarrantyWorkOrder      string             `csv:"Warranty Work Order?"`
	PartsOnlyWarranty      string             `csv:"Parts Only Warranty?"`
	NotToExceedAmount      float64            `csv:"Not to Exceed Amount"`
	ReadyToInvoice         string             `csv:"Ready to Invoice"`
	BillingTeamStatus      string             `csv:"Billing Team Status"`
	BillingRejectionReason string             `csv:"Billing Rejection Reason"`
	NonBillableReason      string             `csv:"Non Billable Reason"`
	RejectedForCorrection  string             `csv:"Rejected for Technician Correction"`
	RevisitReason          string             `csv:"Revisit Reason"`
	CanceledReason         string             `csv:"Canceled Reason"`
	CreatedDateTime        *time.Time         `csv:"Created Date/Time"`
	ScheduledDateTime      *time.Time         `csv:"Scheduled Date Time"`
	PreviousScheduledDate  *time.Time         `csv:"Previous Scheduled Date Time"`
	ResponseDueDateTime    *time.Time         `csv:"Onsite Response Customer By"`
	TravelStartDateTime    *time.Time         `csv:"Start Travel DateTime"`
	WorkStartDateTime      *time.Time         `csv:"Start Work DateTime"`
	AcknowledgedDateTime   *time.Time         `csv:"Acknowledged By Technician Date Time"`
	AcknowledgedDateTime2  *time.Time         `csv:"First Acknowledged By Technician"`
	CanceledDateTime       *time.Time         `csv:"Canceled Date Time"`
	RevisitResolutionDue   *time.Time         `csv:"Revisit Resolution Due"`
	BillingQueueTime       *time.Time         `csv:"Time Entered Billing Queue"`
	InvoiceDate            *time.Time         `csv:"Posted Service Invoice Date"`
	InvoiceNumber          string             `csv:"Posted Service Invoice No"`
	InvoiceAmount          float64            `csv:"Posted Service Invoice Amount"`
	TotalExcludingLabor    float64            `csv:"WO total excl Quo Labor"`
	PartsCount             int                `csv:"WOL Parts Count"`
	TripChargeCount        int                `csv:"Count of trip charge lines"`
	RevisitCount           int                `csv:"Revisit Required Count"`
	ModifiedInPBTCount     int                `csv:"Number of times modified while in PBT"`
	ResponseTimeMet        bool               `csv:"Response Time Met"`
	RevisitResolutionMet   bool               `csv:"Revisit Resolution Met"`
	CreatedViaAPI          bool               `csv:"Created via API"`
	IntelligentDispatch    bool               `csv:"SentryTech intelligent dispatch"`
	WorkOrderLines         []CSVWorkOrderLine `csv:"-"`
}

func (wo *CSVWorkOrder) ToDocument() CSVWorkOrderDocument {
	wod := CSVWorkOrderDocument{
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
		RevisitResolutionMet:   wo.RevisitResolutionMet,
		CreatedViaAPI:          wo.CreatedViaAPI,
		IntelligentDispatch:    wo.IntelligentDispatch,
		Timestamp:              wo.CreatedDateTime,
		Source:                 "csv",
	}

	var workOrderLineDocuments []CSVWorkOrderLineDocument
	for _, wol := range wo.WorkOrderLines {
		workOrderLineDocuments = append(workOrderLineDocuments, wol.ToDocument())
	}

	wod.WorkOrderLines = workOrderLineDocuments

	return wod
}

type CSVWorkOrderLine struct {
	Name                 string `csv:"Work Detail: Line Number"`
	LineStatus           string `csv:"Line Status"`
	ActivityType         string `csv:"Activity Type"`
	GroupMember          string `csv:"Group Member User Name"`
	PartName             string `csv:"Part Name"`
	ProductDescription   string `csv:"Product Description"`
	ConsumedFromLocation string `csv:"Consumed From Location"`
}

func (wol CSVWorkOrderLine) ToDocument() CSVWorkOrderLineDocument {
	return CSVWorkOrderLineDocument(wol)
}

type CSVWorkOrderDocument struct {
	ID                     string                     `json:"id"`
	WorkOrderNumber        string                     `json:"name"`
	OrderType              string                     `json:"order_type"`
	OrderStatus            string                     `json:"order_status"`
	Priority               string                     `json:"priority"`
	Subject                string                     `json:"subject"`
	ProblemSummary         string                     `json:"problem_summary"`
	Fault                  string                     `json:"fault"`
	RootCause              string                     `json:"root_cause"`
	HowFixed               string                     `json:"how_fixed"`
	WorkPerformed          string                     `json:"work_performed"`
	CaseNumber             string                     `json:"case_number"`
	PONumber               string                     `json:"po_number"`
	CustomerID             string                     `json:"customer_id"`
	BillToNavisionID       string                     `json:"bill_to_navision_id"`
	ServiceTeam            string                     `json:"service_team"`
	PrimaryTechName        string                     `json:"primary_tech_name"`
	Territory              string                     `json:"territory"`
	Location               string                     `json:"location_name"`
	Latitude               float64                    `json:"latitude"`
	Longitude              float64                    `json:"longitude"`
	WarrantyWorkOrder      string                     `json:"warranty_work_order"`
	PartsOnlyWarranty      string                     `json:"parts_only_warranty"`
	NotToExceedAmount      float64                    `json:"not_to_exceed_amount"`
	ReadyToInvoice         string                     `json:"ready_to_invoice"`
	BillingTeamStatus      string                     `json:"billing_team_status"`
	BillingRejectionReason string                     `json:"billing_rejection_reason"`
	NonBillableReason      string                     `json:"non_billable_reason"`
	RejectedForCorrection  string                     `json:"rejected_for_correction"`
	RevisitReason          string                     `json:"revisit_reason"`
	CanceledReason         string                     `json:"canceled_reason"`
	Timestamp              *time.Time                 `json:"@timestamp"`
	CreatedDateTime        *time.Time                 `json:"created_date_time"`
	ScheduledDateTime      *time.Time                 `json:"scheduled_date_time"`
	PreviousScheduledDate  *time.Time                 `json:"previous_scheduled_date"`
	ResponseDueDateTime    *time.Time                 `json:"response_due_date_time"`
	TravelStartDateTime    *time.Time                 `json:"travel_start_date_time"`
	WorkStartDateTime      *time.Time                 `json:"work_start_date_time"`
	AcknowledgedDateTime   *time.Time                 `json:"acknowledged_date_time"`
	AcknowledgedDateTime2  *time.Time                 `json:"acknowledged_date_time_2"`
	CanceledDateTime       *time.Time                 `json:"canceled_date_time"`
	RevisitResolutionDue   *time.Time                 `json:"revisit_resolution_due"`
	BillingQueueTime       *time.Time                 `json:"billing_queue_time"`
	InvoiceDate            *time.Time                 `json:"invoice_date"`
	InvoiceNumber          string                     `json:"invoice_number"`
	InvoiceAmount          float64                    `json:"invoice_amount"`
	TotalExcludingLabor    float64                    `json:"total_excluding_labor"`
	PartsCount             int                        `json:"parts_count"`
	TripChargeCount        int                        `json:"trip_charge_count"`
	RevisitCount           int                        `json:"revisit_count"`
	ModifiedInPBTCount     int                        `json:"modified_in_pbt_count"`
	ResponseTimeMet        bool                       `json:"response_time_met"`
	RevisitResolutionMet   bool                       `json:"revisit_resolution_met"`
	CreatedViaAPI          bool                       `json:"created_via_api"`
	IntelligentDispatch    bool                       `json:"intelligent_dispatch"`
	WorkOrderLines         []CSVWorkOrderLineDocument `json:"work_order_lines"`
	Source                 string                     `json:"source"`
}

type CSVWorkOrderLineDocument struct {
	Name                 string `json:"name"`
	LineStatus           string `json:"line_status"`
	ActivityType         string `json:"activity_type"`
	GroupMember          string `json:"group_member"`
	PartName             string `json:"part_name"`
	ProductDescription   string `json:"product_description"`
	ConsumedFromLocation string `json:"consumed_from_location"`
}
