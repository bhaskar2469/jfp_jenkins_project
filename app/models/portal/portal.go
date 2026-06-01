package portal

type Error struct {
	Status   bool     `json:"status"`
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	Messages []string `json:"messages"`
}

/* Site Groups Response Start */
type SiteGroupsResponse struct {
	Error       Error         `json:"error"`
	Entities    []interface{} `json:"entities"`
	EntityLists []interface{} `json:"entityLists"`
	Attributes  struct {
		Total string `json:"total"`
	} `json:"attributes"`
	DataLists []interface{}          `json:"dataLists"`
	Maps      map[string]interface{} `json:"maps"`
	Objects   struct {
		SiteGroups []SiteGroup `json:"groups"`
	} `json:"objects"`
	JSON map[string]interface{} `json:"json"`
}

type SiteGroup struct {
	OrganizationID   int    `json:"organizationId"`
	SequenceNumber   string `json:"sequenceNumber"`
	GroupName        string `json:"groupName"`
	IsStatic         bool   `json:"isStatic"`
	GroupID          int    `json:"groupId"`
	KeyName          string `json:"keyName"`
	Count            string `json:"count"`
	OperationID      string `json:"operationId"`
	Value            string `json:"value"`
	GroupDescription string `json:"groupDescription"`
}

/* Site Groups Response End */

/* Site Request / Response Start */
type SiteRequest struct {
	Country                           *string `json:"country,omitempty" default:""`
	State                             *string `json:"state,omitempty" default:""`
	IsStatePartial                    *bool   `json:"isStatePartial,omitempty" default:"true"`
	City                              *string `json:"city,omitempty" default:""`
	IsCityPartial                     *bool   `json:"isCityPartial,omitempty" default:"true"`
	PostalCode                        *string `json:"postalCode,omitempty" default:""`
	IsPostalCodePartial               *bool   `json:"isPostalCodePartial,omitempty" default:"true"`
	SortBy                            *string `json:"sortBy,omitempty" default:"status"`
	IsAscOrder                        *bool   `json:"isAscOrder,omitempty" default:"false"`
	SiteName                          *string `json:"siteName,omitempty" default:""`
	StoreNumber                       *string `json:"storeNumber,omitempty" default:""`
	SiteId                            *string `json:"siteId,omitempty" default:""`
	StreetAddress                     *string `json:"streetAddress,omitempty" default:""`
	Status                            *string `json:"status,omitempty" default:""`
	CommaSeparatedOrganizationId      *string `json:"commaSeparatedOrganizationId,omitempty" default:"8000103646"`
	From                              *int    `json:"from,omitempty" default:"0"`
	PageSize                          *int    `json:"pageSize,omitempty" default:"1000"`
	IsSiteIdPartial                   *bool   `json:"isSiteIdPartial,omitempty" default:"false"`
	IsMapView                         *bool   `json:"isMapView,omitempty" default:"false"`
	MapViewLimit                      *int    `json:"mapViewLimit,omitempty" default:"0"`
	DeviceCategories                  *string `json:"deviceCategories,omitempty" default:""`
	DispenserSecurityAlarms           *int    `json:"dispenserSecurityAlarms,omitempty" default:"0"`
	DispenserSecurityAlarmsFilterType *string `json:"dispenserSecurityAlarmsFilterType,omitempty" default:""`
	QuickSearchParam                  *string `json:"quickSearchParam,omitempty" default:""`
	CommaSeparatedTimeZone            *string `json:"commaSeparatedTimeZone,omitempty" default:""`
	Address                           *string `json:"address,omitempty" default:""`
	OnlySiteId                        *bool   `json:"onlySiteId,omitempty" default:"false"`
	Brand                             *string `json:"brand,omitempty" default:""`
}

type SiteResponse struct {
	Result struct {
		Total    int    `json:"total"`
		SiteList []Site `json:"siteList"`
	} `json:"result"`
}

type Site struct {
	Country                 string                 `json:"country"`
	StoreNumber             string                 `json:"storeNumber"`
	DispenserSecurityAlarms int                    `json:"dispenserSecurityAlarms"`
	City                    string                 `json:"city"`
	Latitude                float64                `json:"latitude"`
	PostalCode              string                 `json:"postalCode"`
	County                  string                 `json:"county"`
	SiteName                string                 `json:"siteName"`
	WarningDeviceCount      int                    `json:"warningDeviceCount"`
	DownDeviceCount         int                    `json:"downDeviceCount"`
	State                   string                 `json:"state"`
	NoOfRegisteredDevices   int                    `json:"noOfRegisteredDevices"`
	Brand                   string                 `json:"brand"`
	Longitude               float64                `json:"longitude"`
	TimeZoneID              string                 `json:"timeZoneId"`
	ErrorDeviceCount        int                    `json:"errorDeviceCount"`
	MaintenanceDeviceCount  int                    `json:"maintenanceDeviceCount"`
	LastCommunicationUTC    string                 `json:"lastCommunicationUTC"`
	OfflineDeviceCount      int                    `json:"offlineDeviceCount"`
	StreetAddress           string                 `json:"streetAddress"`
	Phone                   string                 `json:"phone"`
	SiteID                  int                    `json:"siteId"`
	StatusByDeviceCategory  map[string]DeviceStats `json:"statusByDeviceCategory"`
	Status                  string                 `json:"status"`
}

type DeviceStats struct {
	Total         int            `json:"total"`
	CountByStatus map[string]int `json:"countByStatus"`
	Status        string         `json:"status"`
}

/* Site Response End */

/* Device Response Start */
type DeviceResponse struct {
	Devices []Device `json:"devices"`
	Total   int      `json:"total"`
}

type Device struct {
	Country                 string        `json:"country"`
	StoreNumber             string        `json:"storeNumber"`
	Components              []Component   `json:"components"`
	DispenserSecurityAlarms int           `json:"dispenserSecurityAlarms"`
	Acknowledged            bool          `json:"acknowledged"`
	Software                []interface{} `json:"software"`
	City                    string        `json:"city"`
	County                  string        `json:"county"`
	SiteName                string        `json:"siteName"`
	Description             string        `json:"description"`
	ComponentStatus         string        `json:"componentStatus"`
	FuelingPosition         []string      `json:"fuelingPosition"`
	DeviceID                int           `json:"deviceId"`
	LocalID                 string        `json:"localId"`
	FormattedTimestamp      string        `json:"formattedTimestamp"`
	DeviceTypeCode          string        `json:"deviceTypeCode"`
	DeviceStatusPriority    int           `json:"deviceStatusPriority"`
	Model                   string        `json:"model"`
	State                   string        `json:"state"`
	WarrantyExpired         bool          `json:"warrantyExpired"`
	Brand                   string        `json:"brand"`
	SerialNumber            string        `json:"serialNumber"`
	TimeZoneID              string        `json:"timeZoneId"`
	IPAddress               string        `json:"ipAddress"`
	Phone                   string        `json:"phone"`
	StreetAddress           string        `json:"streetAddress"`
	TimestampFormatted      string        `json:"timestampFormatted"`
	SiteID                  int           `json:"siteId"`
	LastStatus              string        `json:"lastStatus"`
	Status                  string        `json:"status"`
	Category                string        `json:"category,omitempty"`
	ProxyDeviceId           string        `json:"proxyDeviceId,omitempty"`
	IP                      string        `json:"ip,omitempty"`
	Mac                     string        `json:"mac,omitempty"`
	Gateway                 string        `json:"gateway,omitempty"`
	InvSiteId               string        `json:"invSiteId,omitempty"`
	MacAddress              string        `json:"macAddress,omitempty"`
}

type Component struct {
	Component          string `json:"component"`
	FieldName          string `json:"fieldName"`
	TimestampFormatted string `json:"timestampFormatted"`
	ComponentName      string `json:"componentName"`
	DeviceID           int    `json:"deviceId"`
	FieldValue         string `json:"fieldValue"`
	Status             string `json:"status"`
}

/* Device Response End */

/* Component Response Start */
type ComponentResponse struct {
	Error       Error                  `json:"error"`
	Entities    []interface{}          `json:"entities"`
	EntityLists []interface{}          `json:"entityLists"`
	Attributes  map[string]string      `json:"attributes"`
	DataLists   []interface{}          `json:"dataLists"`
	Maps        map[string]interface{} `json:"maps"`
	Objects     struct {
		Components       []Component       `json:"components"`
		ComponentStatus  map[string]string `json:"componentStatus"`
		DeviceTimeZone   DeviceTimeZone    `json:"deviceTimeZone"`
		SoftwareVersions []SoftwareVersion `json:"softwareVersions"`
	} `json:"objects"`
	JSON interface{} `json:"json"`
}

type DeviceTimeZone struct {
	DeviceID   string `json:"deviceId"`
	TimeZoneID string `json:"timeZoneId"`
}

type SoftwareVersion struct {
	SoftwareName string `json:"softwareName"`
	DeviceID     int    `json:"deviceId"`
	Version      string `json:"version"`
}

/* Component Response End */

/* Site Topology Response Start */
type SiteTopologyResponse struct {
	POS               []POS          `json:"POS"`
	DISPENSER         []Dispenser    `json:"DISPENSER"`
	AllDeviceIds      []string       `json:"allDeviceIds"`
	AllDeviceStatuses []DeviceStatus `json:"allDeviceStatuses"`
}

type POS struct {
	Devices []Device `json:"devices"`
}

type Dispenser struct {
	FuelingPositions []FuelingPosition `json:"fuelingPositions,omitempty"`
	FuelingPositionA int               `json:"fuelingPositionA,omitempty"`
	FuelingPositionB int               `json:"fuelingPositionB,omitempty"`
	Devices          []Device          `json:"devices"`
	Ranking          int               `json:"ranking"`
	FuelingPosition  int               `json:"fuelingPosition,omitempty"`
}

type FuelingPosition struct {
	Devices []Device `json:"devices"`
	ID      int      `json:"id"`
}

type DeviceStatus struct {
	DeviceTypeCode          string            `json:"deviceTypeCode"`
	Components              []ComponentStatus `json:"components"`
	DispenserSecurityAlarms int               `json:"dispenserSecurityAlarms"`
	Acknowledged            bool              `json:"acknowledged"`
	Software                []interface{}     `json:"software"`
	WarrantyExpired         bool              `json:"warrantyExpired"`
	FuelingPosition         []interface{}     `json:"fuelingPosition"`
	DeviceId                int               `json:"deviceId"`
	Status                  string            `json:"status"`
}

type ComponentStatus struct {
	Component          string `json:"component"`
	Status             string `json:"status"`
	Timestamp          string `json:"timestamp"`
	TimestampFormatted string `json:"timestampFormatted"`
}

/* Site Topology Response End */
