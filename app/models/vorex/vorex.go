package vorex

import (
	"jfsentrytech/shared"
	"time"
)

type Error struct {
	Code        int      `json:"Code"`
	Message     string   `json:"Message"`
	Details     string   `json:"Details"`
	StackStrace string   `json:"StackStrace"`
	SubErrors   []string `json:"SubErrors"`
}

type AuthResponse struct {
	Success bool       `json:"Success"`
	Error   Error      `json:"Error"`
	Result  AuthResult `json:"Result"`
}

type AuthResult struct {
	AccessToken          string    `json:"AccessToken"`
	RefreshToken         string    `json:"RefreshToken"`
	AccessTokenExpireOn  time.Time `json:"AccessTokenExpireOn"`
	RefreshTokenExpireOn time.Time `json:"RefreshTokenExpireOn"`
}

type TicketSearchResponse struct {
	Success      bool     `json:"Success"`
	Error        Error    `json:"Error"`
	Result       []Ticket `json:"Result"`
	TotalRecords int      `json:"TotalRecords"`
}

type Ticket struct {
	Id                         int       `json:"Id"`
	CreatedBy                  int       `json:"CreatedBy"`
	CreatedOn                  time.Time `json:"CreatedOn"`
	ModifiedBy                 int       `json:"ModifiedBy"`
	ModifiedOn                 time.Time `json:"ModifiedOn"`
	TenantName                 string    `json:"TenantName"`
	TicketNumber               string    `json:"TicketNumber"`
	Title                      string    `json:"Title"`
	Details                    string    `json:"Details"`
	AccountId                  int       `json:"AccountId"`
	LocationId                 int       `json:"LocationId"`
	AccountCode                string    `json:"AccountCode"`
	AccountName                string    `json:"AccountName"`
	ContactId                  int       `json:"ContactId"`
	ContactName                string    `json:"ContactName"`
	QueueId                    int       `json:"QueueId"`
	QueueName                  string    `json:"QueueName"`
	StatusId                   int       `json:"StatusId"`
	StatusName                 string    `json:"StatusName"`
	StatusColor                string    `json:"StatusColor"`
	StatusForeColor            string    `json:"StatusForeColor"`
	StatusOrder                int       `json:"StatusOrder"`
	PriorityId                 int       `json:"PriorityId"`
	PriorityName               string    `json:"PriorityName"`
	PriorityColor              string    `json:"PriorityColor"`
	TypeId                     int       `json:"TypeId"`
	TypeName                   string    `json:"TypeName"`
	IssueTypeId                int       `json:"IssueTypeId"`
	IssueTypeName              string    `json:"IssueTypeName"`
	SubIssueTypeId             int       `json:"SubIssueTypeId"`
	SubIssueTypeName           string    `json:"SubIssueTypeName"`
	ContractId                 int       `json:"ContractId"`
	ContractNumber             string    `json:"ContractNumber"`
	ContractName               string    `json:"ContractName"`
	AssigneeId                 int       `json:"AssigneeId"`
	AssigneeName               string    `json:"AssigneeName"`
	WorkTypeId                 int       `json:"WorkTypeId"`
	WorkTypeName               string    `json:"WorkTypeName"`
	TicketRecurringMasterId    int       `json:"TicketRecurringMasterId"`
	Recurring                  int       `json:"Recurring"`
	SLAStatusEventId           int       `json:"SLAStatusEventId"`
	SourceId                   int       `json:"SourceId"`
	SLAId                      int       `json:"SLAId"`
	SLAObjectiveId             int       `json:"SLAObjectiveId"`
	SLAName                    string    `json:"SLAName"`
	IsScheduled                int       `json:"IsScheduled"`
	HardwareAssetId            int       `json:"HardwareAssetId"`
	HasMetSLA                  int       `json:"HasMetSLA"`
	ActualPauseMinutes         int       `json:"ActualPauseMinutes"`
	ActualFirstResponseMinutes int       `json:"ActualFirstResponseMinutes"`
	ActualResolutionMinutes    int       `json:"ActualResolutionMinutes"`
	IsSLAPaused                int       `json:"IsSLAPaused"`
	SLAStatusEnum              int       `json:"SLAStatusEnum"`
	OpenDate                   time.Time `json:"OpenDate"`
	DueDate                    time.Time `json:"DueDate"`
	CompletedDate              time.Time `json:"CompletedDate"`
	ReOpenedDate               time.Time `json:"ReOpenedDate"`
	LastActivityUpdate         time.Time `json:"LastActivityUpdate"`
	ResolutionTargetTime       time.Time `json:"ResolutionTargetTime"`
	ResolutionActualTime       time.Time `json:"ResolutionActualTime"`
	FirstResponseTargetTime    time.Time `json:"FirstResponseTargetTime"`
	FirstResponseActualTime    time.Time `json:"FirstResponseActualTime"`
	SLALastPausedTime          time.Time `json:"SLALastPausedTime"`
	SLALastResumedTime         time.Time `json:"SLALastResumedTime"`
	LastStatusUpdate           time.Time `json:"LastStatusUpdate"`
	LastPriorityUpdate         time.Time `json:"LastPriorityUpdate"`
	LastQueueUpdate            time.Time `json:"LastQueueUpdate"`
	CreatedByName              string    `json:"CreatedByName"`
	CustomFields               string    `json:"CustomFields"`
	HardwareAssetName          string    `json:"HardwareAssetName"`
}

type AccountsResponse struct {
	Success      bool      `json:"Success"`
	Error        Error     `json:"Error"`
	Result       []Account `json:"Result"`
	TotalRecords int       `json:"TotalRecords"`
}

type Account struct {
	Id                     int        `json:"Id"`
	CreatedBy              int        `json:"CreatedBy"`
	CreatedOn              string     `json:"CreatedOn"`
	ModifiedBy             int        `json:"ModifiedBy"`
	ModifiedOn             string     `json:"ModifiedOn"`
	ParentId               int        `json:"ParentId"`
	AccountCode            string     `json:"AccountCode"`
	AccountTypeId          int        `json:"AccountTypeId"`
	AccountType            string     `json:"AccountType"`
	AccountName            string     `json:"AccountName"`
	BusinessTypeId         int        `json:"BusinessTypeId"`
	BusinessType           string     `json:"BusinessType"`
	ServiceTypeId          int        `json:"ServiceTypeId"`
	ServiceType            string     `json:"ServiceType"`
	AccountManagerId       int        `json:"AccountManagerId"`
	AccountManagerUserName string     `json:"AccountManagerUserName"`
	CurrencyId             int        `json:"CurrencyId"`
	CurrencyName           string     `json:"CurrencyName"`
	CreditLimit            float64    `json:"CreditLimit"`
	NetDays                float64    `json:"NetDays"`
	SalesTaxItemId         int        `json:"SalesTaxItemId"`
	SalesTaxItemName       string     `json:"SalesTaxItemName"`
	Website                string     `json:"Website"`
	Description            string     `json:"Description"`
	ClassId                int        `json:"ClassId"`
	ClassName              string     `json:"ClassName"`
	IsActive               bool       `json:"IsActive"`
	IsBilling              bool       `json:"IsBilling"`
	AcquiredDate           string     `json:"AcquiredDate"`
	TenantName             string     `json:"TenantName"`
	Locations              []Location `json:"Locations"`
}

type QueueResponse struct {
	Success bool    `json:"Success"`
	Error   Error   `json:"Error"`
	Result  []Queue `json:"Result"`
}

type Queue struct {
	Id       int    `json:"Id"`
	Name     string `json:"Name"`
	IsActive bool   `json:"IsActive"`
}

type Location struct {
	Id           int       `json:"Id"`
	CreatedBy    int       `json:"CreatedBy"`
	CreatedOn    string    `json:"CreatedOn"`
	ModifiedBy   int       `json:"ModifiedBy"`
	ModifiedOn   string    `json:"ModifiedOn"`
	LocationName string    `json:"LocationName"`
	IsMain       bool      `json:"IsMain"`
	IsActive     bool      `json:"IsActive"`
	TimeZoneId   int       `json:"TimeZoneId"`
	DateFormatId int       `json:"DateFormatId"`
	TimeFormatId int       `json:"TimeFormatId"`
	Addresses    []Address `json:"Addresses"`
}

type Address struct {
	Id            int     `json:"Id"`
	CreatedBy     int     `json:"CreatedBy"`
	CreatedOn     string  `json:"CreatedOn"`
	ModifiedBy    int     `json:"ModifiedBy"`
	ModifiedOn    string  `json:"ModifiedOn"`
	Address1      string  `json:"Address1"`
	Address2      string  `json:"Address2"`
	City          string  `json:"City"`
	State         string  `json:"State"`
	ZipCode       string  `json:"ZipCode"`
	CountryId     int     `json:"CountryId"`
	Country       string  `json:"Country"`
	Phone         string  `json:"Phone"`
	Fax           string  `json:"Fax"`
	Latitude      float64 `json:"Latitude"`
	Longitude     float64 `json:"Longitude"`
	EmailAddress  string  `json:"EmailAddress"`
	IsMain        bool    `json:"IsMain"`
	IsBilling     bool    `json:"IsBilling"`
	AddressTypeId int     `json:"AddressTypeId"`
	AddressType   string  `json:"AddressType"`
}

type TicketRequest struct {
	Title            string            `json:"Title"`
	Details          string            `json:"Details"`
	AccountId        int               `json:"AccountId"`
	LocationId       int               `json:"LocationId"`
	QueueId          int               `json:"QueueId"`
	StatusId         int               `json:"StatusId"`
	PriorityId       int               `json:"PriorityId"`
	TypeId           int               `json:"TypeId"`
	AssigneeId       int               `json:"AssigneeId"`
	SourceId         int               `json:"SourceId"`
	SLAId            int               `json:"SLAId"`
	OpenDate         time.Time         `json:"OpenDate"`
	DueDate          time.Time         `json:"DueDate"`
	CustomFieldsData []CustomFieldData `json:"CustomFieldsData"`
}

type TicketResponse struct {
	Success bool          `json:"Success"`
	Error   Error         `json:"Error"`
	Result  TicketDetails `json:"Result"`
}

type TicketDetails struct {
	Id                         int                    `json:"Id"`
	CreatedBy                  int                    `json:"CreatedBy"`
	CreatedOn                  *shared.JsonCustomTime `json:"CreatedOn"`
	ModifiedBy                 int                    `json:"ModifiedBy"`
	ModifiedOn                 *shared.JsonCustomTime `json:"ModifiedOn"`
	TicketNumber               string                 `json:"TicketNumber"`
	Title                      string                 `json:"Title"`
	Details                    string                 `json:"Details"`
	AccountId                  int                    `json:"AccountId"`
	AccountCode                string                 `json:"AccountCode"`
	AccountName                string                 `json:"AccountName"`
	LocationId                 int                    `json:"LocationId"`
	LocationName               string                 `json:"LocationName"`
	LocationPhone              string                 `json:"LocationPhone"`
	ContactId                  int                    `json:"ContactId"`
	ContactName                string                 `json:"ContactName"`
	ContactPhone               string                 `json:"ContactPhone"`
	ContactEmail               string                 `json:"ContactEmail"`
	SoftwareAssetId            int                    `json:"SoftwareAssetId"`
	SoftwareAssetName          string                 `json:"SoftwareAssetName"`
	HardwareAssetId            int                    `json:"HardwareAssetId"`
	HardwareAssetName          string                 `json:"HardwareAssetName"`
	VSAAssetId                 string                 `json:"VSAAssetId"`
	HasVsaAgent                int                    `json:"HasVsaAgent"`
	StatusId                   int                    `json:"StatusId"`
	StatusName                 string                 `json:"StatusName"`
	StatusColor                string                 `json:"StatusColor"`
	StatusForeColor            string                 `json:"StatusForeColor"`
	StatusOrder                int                    `json:"StatusOrder"`
	PriorityId                 int                    `json:"PriorityId"`
	PriorityName               string                 `json:"PriorityName"`
	PriorityColor              string                 `json:"PriorityColor"`
	TypeId                     int                    `json:"TypeId"`
	TypeName                   string                 `json:"TypeName"`
	IssueTypeId                int                    `json:"IssueTypeId"`
	IssueTypeName              string                 `json:"IssueTypeName"`
	SubIssueTypeId             int                    `json:"SubIssueTypeId"`
	SubIssueTypeName           string                 `json:"SubIssueTypeName"`
	ContractId                 int                    `json:"ContractId"`
	ContractNumber             string                 `json:"ContractNumber"`
	ContractName               string                 `json:"ContractName"`
	WorkTypeId                 int                    `json:"WorkTypeId"`
	WorkTypeName               string                 `json:"WorkTypeName"`
	SLAStatusEventId           int                    `json:"SLAStatusEventId"`
	SourceId                   int                    `json:"SourceId"`
	SourceName                 string                 `json:"SourceName"`
	OpenDate                   *shared.JsonCustomTime `json:"OpenDate"`
	DueDate                    *shared.JsonCustomTime `json:"DueDate"`
	CompletedDate              *shared.JsonCustomTime `json:"CompletedDate"`
	LastActivityUpdate         *shared.JsonCustomTime `json:"LastActivityUpdate"`
	LastStatusUpdate           *shared.JsonCustomTime `json:"LastStatusUpdate"`
	LastPriorityUpdate         *shared.JsonCustomTime `json:"LastPriorityUpdate"`
	OccurrenceCount            int                    `json:"OccurrenceCount"`
	LastOccurrenceDate         *shared.JsonCustomTime `json:"LastOccurrenceDate"`
	CCs                        []CC                   `json:"CCs"`
	RmmTicketReference         string                 `json:"RmmTicketReference"`
	SLAName                    string                 `json:"SLAName"`
	HasMetSLA                  int                    `json:"HasMetSLA"`
	FirstResponseTargetTime    *shared.JsonCustomTime `json:"FirstResponseTargetTime"`
	FirstResponseActualTime    *shared.JsonCustomTime `json:"FirstResponseActualTime"`
	ResolutionActualTime       *shared.JsonCustomTime `json:"ResolutionActualTime"`
	ResolutionTargetTime       *shared.JsonCustomTime `json:"ResolutionTargetTime"`
	SLAStatusEnum              int                    `json:"SLAStatusEnum"`
	TenantId                   int                    `json:"TenantId"`
	QueueId                    int                    `json:"QueueId"`
	QueueName                  string                 `json:"QueueName"`
	AssigneeId                 int                    `json:"AssigneeId"`
	AssigneeName               string                 `json:"AssigneeName"`
	TicketRecurringMasterId    int                    `json:"TicketRecurringMasterId"`
	Recurring                  int                    `json:"Recurring"`
	SLAId                      int                    `json:"SLAId"`
	SLAObjectiveId             int                    `json:"SLAObjectiveId"`
	IsScheduled                int                    `json:"IsScheduled"`
	ActualPauseMinutes         int                    `json:"ActualPauseMinutes"`
	ActualFirstResponseMinutes int                    `json:"ActualFirstResponseMinutes"`
	ActualResolutionMinutes    int                    `json:"ActualResolutionMinutes"`
	IsSLAPaused                int                    `json:"IsSLAPaused"`
	ReOpenedDate               *shared.JsonCustomTime `json:"ReOpenedDate"`
	SLALastPausedTime          *shared.JsonCustomTime `json:"SLALastPausedTime"`
	SLALastResumedTime         *shared.JsonCustomTime `json:"SLALastResumedTime"`
	LastQueueUpdate            *shared.JsonCustomTime `json:"LastQueueUpdate"`
	HasPostedEntries           bool                   `json:"HasPostedEntries"`
	SecondaryAssignees         []SecondaryAssignee    `json:"SecondaryAssignees"`
	CreatedByName              string                 `json:"CreatedByName"`
	TotalExpenses              float64                `json:"TotalExpenses"`
	TotalTimeSpent             float64                `json:"TotalTimeSpent"`
	IsReadOnly                 bool                   `json:"IsReadOnly"`
	OpenDateLocked             bool                   `json:"OpenDateLocked"`
	IntegrationTypeId          int                    `json:"IntegrationTypeId"`
}

type CC struct {
	Id           int    `json:"Id"`
	EmailAddress string `json:"EmailAddress"`
	FullName     string `json:"FullName"`
	EntityType   int    `json:"EntityType"`
}

type SecondaryAssignee struct {
	UserId   int    `json:"UserId"`
	FullName string `json:"FullName"`
}

type TempAttachment struct {
	Id    int    `json:"Id"`
	Name  string `json:"Name"`
	Alias string `json:"Alias"`
}

type CustomFieldData struct {
	Id            int    `json:"Id"`
	CustomFieldId int    `json:"CustomFieldId"`
	Data          string `json:"Data"`
	SettingsId    int    `json:"SettingsId"`
}

type LocationLookupResponse struct {
	Success bool             `json:"Success"`
	Error   Error            `json:"Error"`
	Result  []LocationDetail `json:"Result"`
}

type LocationDetail struct {
	Id     int    `json:"Id"`
	Name   string `json:"Name"`
	IsMain bool   `json:"IsMain"`
}

type TicketTypeLookupResponse struct {
	Success bool         `json:"Success"`
	Error   Error        `json:"Error"`
	Result  []TicketType `json:"Result"`
}

type TicketType struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	IsActive  bool   `json:"isActive"`
	IsDefault bool   `json:"isDefault"`
}

type AssigneeLookupResponse struct {
	Success bool       `json:"Success"`
	Error   Error      `json:"Error"`
	Result  []Assignee `json:"Result"`
}

type Assignee struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	EmailAddress string `json:"emailAddress"`
}

type SLALookupResponse struct {
	Success bool  `json:"Success"`
	Error   Error `json:"Error"`
	Result  []SLA `json:"Result"`
}

type SLA struct {
	Id        int    `json:"Id"`
	Name      string `json:"Name"`
	IsDefault bool   `json:"IsDefault"`
	IsActive  bool   `json:"IsActive"`
}

type PriorityLookupResponse struct {
	Success bool       `json:"Success"`
	Error   Error      `json:"Error"`
	Result  []Priority `json:"Result"`
}

type Priority struct {
	Id        int    `json:"Id"`
	Name      string `json:"Name"`
	Colour    string `json:"colour"`
	IsDefault bool   `json:"isDefault"`
}

type StatusResponse struct {
	Success bool     `json:"Success"`
	Error   Error    `json:"Error"`
	Result  []Status `json:"Result"`
}

type Status struct {
	Id             int    `json:"Id"`
	Name           string `json:"Name"`
	FontColor      string `json:"FontColor"`
	Color          string `json:"Color"`
	StatusOrder    int    `json:"StatusOrder"`
	TypeId         int    `json:"TypeId"`
	IsSystemStatus int    `json:"IsSystemStatus"`
	SlaEventId     int    `json:"SlaEventId"`
	IsActive       bool   `json:"IsActive"`
}

type CustomFieldResponse struct {
	Success bool          `json:"Success"`
	Error   Error         `json:"Error"`
	Result  []CustomField `json:"Result"`
}

type CustomField struct {
	Id           int       `json:"Id" validate:"required"`
	Name         string    `json:"Name" validate:"required,min=1"`
	DataType     int       `json:"DataType" validate:"required"`
	IsRequired   bool      `json:"IsRequired"`
	ErrorMessage string    `json:"ErrorMessage"`
	Settings     []Setting `json:"Settings"`
}

type Setting struct {
	Id       int    `json:"Id"`
	Name     string `json:"Name"`
	IsActive bool   `json:"IsActive"`
}
