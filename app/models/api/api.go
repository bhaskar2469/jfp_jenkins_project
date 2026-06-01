package api

import (
	"encoding/json"
	"fmt"
	"time"
)

type flexString string

func (f *flexString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = flexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = flexString(n.String())
		return nil
	}
	return fmt.Errorf("flexString: cannot unmarshal %s", string(data))
}

type AuthResponse struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int64  `json:"expires_in"`
	RefreshExpiresIn int64  `json:"refresh_expires_in"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	IDToken          string `json:"id_token"`
	NotBeforePolicy  int64  `json:"not-before-policy"`
	SessionState     string `json:"session_state"`
	Scope            string `json:"scope"`
}

type Response struct {
	Data     []Device `json:"data"`
	Metadata Metadata `json:"metadata"`
}

type Metadata struct {
	RequestID string `json:"requestId"`
	Total     int    `json:"total"`
}

type Device struct {
	AssetInfoComponents   AssetInfoComponents  `json:"assetInfoComponents"`
	Brand                 string               `json:"brand"`
	CloudTimestamp        flexString           `json:"cloudTimestamp"`
	Cmds                  map[string]Command   `json:"cmds,omitempty"`
	Components            map[string]Component `json:"components"`
	DeviceID              string               `json:"deviceId"`
	DeviceModel           string               `json:"deviceModel"`
	DeviceTimestamp       flexString           `json:"deviceTimestamp"`
	DeviceType            string               `json:"deviceType"`
	Firmware              map[string]string    `json:"firmware"`
	IPAddress             string               `json:"ip"`
	LocalID               string               `json:"localId"`
	Location              Location             `json:"location"`
	OrganizationID        []string             `json:"organizationId"`
	ParentDeviceID        string               `json:"parentDeviceId"`
	ParentDeviceType      string               `json:"parentDeviceType"`
	SerialNumber          string               `json:"serialNumber"`
	SiteID                string               `json:"siteId"`
	SiteName              string               `json:"siteName"`
	Status                string               `json:"status"`
	Cause                 string               `json:"cause,omitempty"`
	TimeZone              string               `json:"timeZone"`
	D2CProtocol           string               `json:"d2cProtocol,omitempty"`
	DispenserSerialNumber string               `json:"dispenserSerialNumber,omitempty"`
}

type AssetInfoComponents map[string]ComponentInfo

type ComponentInfo struct {
	Attributes interface{} `json:"attributes,omitempty"`
	Remove     bool        `json:"remove,omitempty"`
}

type Command struct {
	Request  string `json:"request"`
	Response string `json:"response"`
	Remove   bool   `json:"remove,omitempty"`
}

type Component struct {
	Attribute       map[string]interface{} `json:"attribute,omitempty"`
	CloudTimestamp  flexString             `json:"cloudTimestamp"`
	DeviceTimestamp flexString             `json:"deviceTimestamp"`
	Status          string                 `json:"status"`
	Cause           string                 `json:"cause,omitempty"`
}

type Location struct {
	Coordinates []float64 `json:"coordinates"`
	Type        string    `json:"type"`
}

type EventData struct {
	Attribute       *EventAttribute `json:"attribute,omitempty"`
	CloudTimestamp  flexString      `json:"cloudTimestamp"`
	Component       string          `json:"component,omitempty"`
	DeviceID        string          `json:"deviceId"`
	DeviceTimestamp flexString      `json:"deviceTimestamp"`
	DeviceType      string          `json:"deviceType"`
	MessageID       string          `json:"messageId"`
	SiteID          string          `json:"siteId"`
	Status          string          `json:"status,omitempty"`
	TimeZone        string          `json:"timeZone"`
}

type EventAttribute struct {
	Message    string      `json:"message,omitempty"`
	Diagnostic *Diagnostic `json:"diagnostic,omitempty"`
}

type Diagnostic struct {
	CPU         int     `json:"cpu"`
	RAM         int     `json:"ram"`
	Storage     Storage `json:"storage"`
	Temperature Temp    `json:"temperature"`
}

type Storage struct {
	Data int `json:"data"`
	Root int `json:"root"`
}

type Temp struct {
	Border int `json:"border"`
	CPU    int `json:"cpu"`
	Radio  int `json:"radio"`
}

type EKOSUser struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
}

type EKOSFuelSite struct {
	ID        string  `json:"id"`
	SiteID    string  `json:"site_id"`
	SiteName  string  `json:"site_name"`
	Address   string  `json:"address"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	ZipCode   string  `json:"zip_code"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type EKOSATGDelivery struct {
	ID              string    `json:"id"`
	DeliveryID      string    `json:"delivery_id"`
	SiteID          string    `json:"site_id"`
	FuelType        string    `json:"fuel_type"`
	VolumeDelivered float64   `json:"volume_delivered"`
	Unit            string    `json:"unit"`
	DeliveryDate    time.Time `json:"delivery_date"`
	Status          string    `json:"status"`
	DriverName      string    `json:"driver_name"`
	TruckID         string    `json:"truck_id"`
}

type EKOSBulkFuelDelivery struct {
	ID              string    `json:"id"`
	DeliveryID      string    `json:"delivery_id"`
	SiteID          string    `json:"site_id"`
	FuelType        string    `json:"fuel_type"`
	VolumeDelivered float64   `json:"volume_delivered"`
	Unit            string    `json:"unit"`
	DeliveryDate    time.Time `json:"delivery_date"`
	Status          string    `json:"status"`
	SupplierName    string    `json:"supplier_name"`
	PurchaseOrder   string    `json:"purchase_order"`
	CostPerGallon   float64   `json:"cost_per_gallon"`
	TotalCost       float64   `json:"total_cost"`
}

type EKOSFuelPrice struct {
	ID             string    `json:"id"`
	SiteID         string    `json:"site_id"`
	FuelType       string    `json:"fuel_type"`
	PricePerGallon float64   `json:"price_per_gallon"`
	EffectiveDate  time.Time `json:"effective_date"`
	PriceType      string    `json:"price_type"`
}

type EKOSInventoryReading struct {
	ID            string    `json:"id"`
	SiteID        string    `json:"site_id"`
	FuelType      string    `json:"fuel_type"`
	VolumeReading float64   `json:"volume_reading"`
	Unit          string    `json:"unit"`
	ReadingDate   time.Time `json:"reading_date"`
	TankNumber    string    `json:"tank_number"`
	Temperature   float64   `json:"temperature"`
	Density       float64   `json:"density"`
}

type EKOSTransaction struct {
	ID              string    `json:"id"`
	TransactionID   string    `json:"transaction_id"`
	SiteID          string    `json:"site_id"`
	UserID          string    `json:"user_id"`
	TransactionType string    `json:"transaction_type"`
	FuelType        string    `json:"fuel_type"`
	Volume          float64   `json:"volume"`
	Unit            string    `json:"unit"`
	PricePerGallon  float64   `json:"price_per_gallon"`
	TotalAmount     float64   `json:"total_amount"`
	TransactionDate time.Time `json:"transaction_date"`
	PaymentMethod   string    `json:"payment_method"`
	ReferenceNumber string    `json:"reference_number"`
	Notes           string    `json:"notes"`
}

type EKOSResponse struct {
	Data interface{} `json:"data"`
}

type WarmStartCommand struct {
	Targets WarmStartTargetSpec `json:"targets"`
	Retry   WarmStartRetrySpec  `json:"retry"`
}

type WarmStartTargetSpec struct {
	TargetList     []string              `json:"targetList,omitempty"`
	TargetSiteList []WarmStartSiteTarget `json:"targetSiteList,omitempty"`
	TargetFilter   string                `json:"targetFilter,omitempty"`
}

type WarmStartSiteTarget struct {
	SiteID  string `json:"siteId"`
	LocalID string `json:"localId"`
}

type WarmStartRetrySpec struct {
	RetryCount    int64 `json:"retryCount"`
	RetryInterval int64 `json:"retryInterval"`
}

type WarmStartOperation struct {
	OperationID      string                     `json:"operationId"`
	TargetCountTotal int                        `json:"targetCountTotal"`
	TargetSpec       WarmStartTargetSpec        `json:"targetSpec"`
	RetrySpec        WarmStartRetrySpec         `json:"retrySpec"`
	TargetStatus     map[string]OperationStatus `json:"targetStatus"`
}

type OperationStatus struct {
	Complete  bool   `json:"complete"`
	Status    string `json:"status"`
	Success   bool   `json:"success"`
	Timestamp int64  `json:"timestamp"`
}
