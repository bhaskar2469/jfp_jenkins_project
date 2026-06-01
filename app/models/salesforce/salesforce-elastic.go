package salesforce

import "time"

type ElasticWorkOrderDocument struct {
	ID                     string                      `json:"id"`
	VorexId                int                         `json:"vorex_id"`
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
	Latitude               float64                     `json:"latitude"`
	Longitude              float64                     `json:"longitude"`
	WarrantyWorkOrder      string                      `json:"warranty_work_order"`
	PartsOnlyWarranty      string                      `json:"parts_only_warranty"`
	NotToExceedAmount      float64                     `json:"not_to_exceed_amount"`
	ReadyToInvoice         string                      `json:"ready_to_invoice"`
	BillingTeamStatus      string                      `json:"billing_team_status"`
	BillingRejectionReason string                      `json:"billing_rejection_reason"`
	NonBillableReason      string                      `json:"non_billable_reason"`
	RejectedForCorrection  string                      `json:"rejected_for_correction"`
	RevisitReason          string                      `json:"revisit_reason"`
	CanceledReason         string                      `json:"canceled_reason"`
	Timestamp              time.Time                   `json:"@timestamp"`
	CreatedDateTime        time.Time                   `json:"created_date_time"`
	ScheduledDateTime      time.Time                   `json:"scheduled_date_time"`
	PreviousScheduledDate  time.Time                   `json:"previous_scheduled_date"`
	ResponseDueDateTime    time.Time                   `json:"response_due_date_time"`
	TravelStartDateTime    time.Time                   `json:"travel_start_date_time"`
	WorkStartDateTime      time.Time                   `json:"work_start_date_time"`
	AcknowledgedDateTime   time.Time                   `json:"acknowledged_date_time"`
	AcknowledgedDateTime2  time.Time                   `json:"acknowledged_date_time_2"`
	CanceledDateTime       time.Time                   `json:"canceled_date_time"`
	RevisitResolutionDue   time.Time                   `json:"revisit_resolution_due"`
	BillingQueueTime       time.Time                   `json:"billing_queue_time"`
	InvoiceDate            time.Time                   `json:"invoice_date"`
	InvoiceNumber          string                      `json:"invoice_number"`
	InvoiceAmount          float64                     `json:"invoice_amount"`
	TotalExcludingLabor    float64                     `json:"total_excluding_labor"`
	PartsCount             int                         `json:"parts_count"`
	TripChargeCount        int                         `json:"trip_charge_count"`
	RevisitCount           int                         `json:"revisit_count"`
	ModifiedInPBTCount     int                         `json:"modified_in_pbt_count"`
	ResponseTimeMet        bool                        `json:"response_time_met"`
	CreatedViaAPI          bool                        `json:"created_via_api"`
	IntelligentDispatch    bool                        `json:"intelligent_dispatch"`
	WorkOrderLines         []JsonWorkOrderLineDocument `json:"work_order_lines"`
	Source                 string                      `json:"source"`
	AccountName            string                      `json:"account_str"`
	SiteId                 string                      `json:"gilbarco_id_str"`
	SiteName               string                      `json:"site_name_str"`
}

type ElasticWorkOrderLineDocument struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	LineStatus           string    `json:"line_status"`
	ActivityType         string    `json:"activity_type"`
	GroupMember          string    `json:"group_member"`
	PartName             string    `json:"part_name"`
	ProductDescription   string    `json:"product_description"`
	ConsumedFromLocation string    `json:"consumed_from_location"`
	ActualQuantity       float64   `json:"actual_quantity"`
	ActualPrice          float64   `json:"actual_price"`
	TotalPrice           float64   `json:"total_price"`
	Cost                 float64   `json:"cost"`
	StartDateTime        time.Time `json:"start_date_time"`
	EndDateTime          time.Time `json:"end_date_time"`
}
