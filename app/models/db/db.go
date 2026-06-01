package db

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Account struct {
	gorm.Model
	Name        string
	Emails      string
	SiteGroupId uint
	SiteCount   string
	SiteIds     string
	VorexId     int
	IsActive    bool       `gorm:"default:true"`
	DeletedAt   *time.Time `gorm:"index"`
}

type Site struct {
	gorm.Model
	AccountID             uint
	Brand                 string
	StoreNumber           string
	SiteName              string
	PostalCode            string
	City                  string
	Country               string
	County                string
	Latitude              float64
	Longitude             float64
	TimeZoneID            string
	StreetAddress         string
	Phone                 string
	NoOfRegisteredDevices int
	IsActive              bool       `gorm:"default:true"`
	DeletedAt             *time.Time `gorm:"index"`
}

type Device struct {
	gorm.Model
	LocalID          int
	ParentDeviceID   uint
	ParentDeviceType string
	DeviceTypeCode   string
	DeviceBrand      string `gorm:"column:brand"`
	SerialNumber     string
	DeviceModel      string `gorm:"column:model"`
	IPAddress        string
	SiteID           uint
	IsActive         bool       `gorm:"default:true"`
	DeletedAt        *time.Time `gorm:"index"`
}

type SoftwareVersion struct {
	gorm.Model
	DeviceID  uint
	Name      string
	Version   string
	IsActive  bool       `gorm:"default:true"`
	DeletedAt *time.Time `gorm:"index"`
}

type DeviceStatus struct {
	gorm.Model
	DeviceID       uint
	LocalID        int
	SiteID         uint
	Status         string
	Cause          string
	AdditionalInfo json.RawMessage
	Device         Device
	IsActive       bool `gorm:"default:true"`
}

type EKOSUser struct {
	gorm.Model
	UserID    string     `gorm:"uniqueIndex;not null" json:"user_id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Role      string     `json:"role"`
	IsActive  bool       `gorm:"default:true"`
	DeletedAt *time.Time `gorm:"index"`
}

func (EKOSUser) TableName() string {
	return "ekos_users"
}

type EKOSFuelSite struct {
	gorm.Model
	SiteID    string     `gorm:"uniqueIndex;not null" json:"site_id"`
	SiteName  string     `gorm:"not null" json:"site_name"`
	Address   string     `json:"address"`
	City      string     `json:"city"`
	State     string     `json:"state"`
	ZipCode   string     `json:"zip_code"`
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	IsActive  bool       `gorm:"default:true"`
	DeletedAt *time.Time `gorm:"index"`
}

func (EKOSFuelSite) TableName() string {
	return "ekos_fuel_sites"
}

type EKOSATGDelivery struct {
	gorm.Model
	DeliveryID          string     `gorm:"uniqueIndex;not null" json:"delivery_id"`
	SiteID              string     `gorm:"not null" json:"site_id"`
	SiteName            string     `json:"site_name"`
	SiteNumber          string     `json:"site_number"`
	TankID              string     `gorm:"not null" json:"tank_id"`
	TankName            string     `json:"tank_name"`
	TankNumber          string     `json:"tank_number"`
	TankStatus          string     `json:"tank_status"`
	TankCapacity        int64      `json:"tank_capacity"`
	ProductID           int64      `json:"product_id"`
	ProductName         string     `gorm:"not null" json:"product_name"`
	DeliveryDate        *time.Time `gorm:"not null" json:"delivery_date"`
	StartedAt           *time.Time `gorm:"not null" json:"started_at"`
	EndedAt             *time.Time `gorm:"not null" json:"ended_at"`
	StartingVolume      float64    `json:"starting_volume"`
	StartingTCVolume    float64    `json:"starting_tc_volume"`
	StartingWaterLevel  float64    `json:"starting_water_level"`
	StartingTemperature float64    `json:"starting_temperature"`
	StartingHeight      float64    `json:"starting_height"`
	EndingWaterLevel    float64    `json:"ending_water_level"`
	EndingTemperature   float64    `json:"ending_temperature"`
	EndingHeight        float64    `json:"ending_height"`
	VolumeDelivered     float64    `gorm:"not null" json:"volume_delivered"`
	DeliveredTCVolume   float64    `json:"delivered_tc_volume"`
	Unit                string     `gorm:"default:'gallons'" json:"unit"`
	Status              string     `gorm:"default:'delivered'" json:"status"`
	DriverName          string     `json:"driver_name"`
	TruckID             string     `json:"truck_id"`
	IsActive            bool       `gorm:"default:true"`
	DeletedAt           *time.Time `gorm:"index"`
}

func (EKOSATGDelivery) TableName() string {
	return "ekos_atg_deliveries"
}

type EKOSBulkFuelDelivery struct {
	gorm.Model
	DeliveryID      string     `gorm:"uniqueIndex;not null" json:"delivery_id"`
	SiteID          string     `gorm:"not null" json:"site_id"`
	FuelType        string     `gorm:"not null" json:"fuel_type"`
	VolumeDelivered float64    `gorm:"not null" json:"volume_delivered"`
	Unit            string     `gorm:"default:'gallons'" json:"unit"`
	DeliveryDate    *time.Time `gorm:"not null" json:"delivery_date"`
	Status          string     `gorm:"default:'delivered'" json:"status"`
	SupplierName    string     `json:"supplier_name"`
	PurchaseOrder   string     `json:"purchase_order"`
	CostPerGallon   float64    `json:"cost_per_gallon"`
	TotalCost       float64    `json:"total_cost"`
	IsActive        bool       `gorm:"default:true"`
	DeletedAt       *time.Time `gorm:"index"`
}

func (EKOSBulkFuelDelivery) TableName() string {
	return "ekos_bulk_fuel_deliveries"
}

type EKOSFuelPrice struct {
	gorm.Model
	SiteID         string     `gorm:"not null" json:"site_id"`
	FuelType       string     `gorm:"not null" json:"fuel_type"`
	PricePerGallon float64    `gorm:"not null" json:"price_per_gallon"`
	EffectiveDate  *time.Time `gorm:"not null" json:"effective_date"`
	PriceType      string     `gorm:"default:'retail'" json:"price_type"`
	IsActive       bool       `gorm:"default:true"`
	DeletedAt      *time.Time `gorm:"index"`
}

func (EKOSFuelPrice) TableName() string {
	return "ekos_fuel_prices"
}

type EKOSInventoryReading struct {
	gorm.Model
	ReadingID         int64      `gorm:"uniqueIndex;not null" json:"reading_id"`
	SiteID            string     `gorm:"not null" json:"site_id"`
	SiteName          string     `json:"site_name"`
	SiteNumber        string     `json:"site_number"`
	TankID            string     `gorm:"not null" json:"tank_id"`
	TankName          string     `json:"tank_name"`
	TankNumber        string     `json:"tank_number"`
	TankStatus        string     `json:"tank_status"`
	TankCapacity      int64      `json:"tank_capacity"`
	ProductID         int64      `json:"product_id"`
	ProductName       string     `gorm:"not null" json:"product_name"`
	VolumeReading     float64    `gorm:"not null" json:"volume_reading"`
	Unit              string     `gorm:"default:'gallons'" json:"unit"`
	ReadingDate       *time.Time `gorm:"not null" json:"reading_date"`
	Temperature       float64    `json:"temperature"`
	WaterLevel        float64    `json:"water_level"`
	WaterVolume       float64    `json:"water_volume"`
	ReadingSource     string     `json:"reading_source"`
	PreviousReadingID int64      `json:"previous_reading_id"`
	IsActive          bool       `gorm:"default:true"`
	DeletedAt         *time.Time `gorm:"index"`
}

func (EKOSInventoryReading) TableName() string {
	return "ekos_inventory_readings"
}

type EKOSTransaction struct {
	gorm.Model
	TransactionID   string     `gorm:"uniqueIndex;not null" json:"transaction_id"`
	SiteID          string     `gorm:"not null" json:"site_id"`
	UserID          string     `json:"user_id"`
	TransactionType string     `gorm:"not null" json:"transaction_type"`
	FuelType        string     `json:"fuel_type"`
	Volume          float64    `json:"volume"`
	Unit            string     `gorm:"default:'gallons'" json:"unit"`
	PricePerGallon  float64    `json:"price_per_gallon"`
	TotalAmount     float64    `json:"total_amount"`
	TransactionDate *time.Time `gorm:"not null" json:"transaction_date"`
	PaymentMethod   string     `json:"payment_method"`
	ReferenceNumber string     `json:"reference_number"`
	Notes           string     `json:"notes"`
	IsActive        bool       `gorm:"default:true"`
	DeletedAt       *time.Time `gorm:"index"`
}

func (EKOSTransaction) TableName() string {
	return "ekos_transactions"
}

type EKOSAPIPollingLog struct {
	gorm.Model
	Endpoint       string     `gorm:"not null" json:"endpoint"`
	StatusCode     int        `json:"status_code"`
	RecordsFetched int        `gorm:"default:0" json:"records_fetched"`
	PollDurationMs int        `json:"poll_duration_ms"`
	ErrorMessage   string     `json:"error_message"`
	PolledAt       *time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"polled_at"`
}

func (EKOSAPIPollingLog) TableName() string {
	return "ekos_api_polling_logs"
}

type DeviceWarmStart struct {
	gorm.Model
	DeviceID      uint            `gorm:"not null;" json:"device_id"`
	StatusID      uint            `gorm:"index" json:"status_id"`
	LocalID       int             `json:"local_id"`
	SiteID        uint            `gorm:"not null;" json:"site_id"`
	Status        string          `gorm:"type:varchar(20);not null" json:"status"`
	OperationID   string          `gorm:"type:varchar(255);" json:"operation_id"`
	AttemptNumber int             `gorm:"not null;default:1" json:"attempt_number"`
	ResponseData  json.RawMessage `gorm:"type:jsonb" json:"response_data"`
	ErrorMessage  string          `gorm:"type:text" json:"error_message"`
	IsActive      bool            `gorm:"default:true;" json:"is_active"`
}

type AccountConfiguration struct {
	gorm.Model
	AccountID   uint            `gorm:"not null;index" json:"account_id"`
	ConfigKey   string          `gorm:"type:varchar(100);not null;index" json:"config_key"`
	ConfigValue json.RawMessage `gorm:"type:jsonb;not null;default:'true'" json:"config_value"`
	DeletedAt   *time.Time      `gorm:"index" json:"deleted_at"`
}

func (AccountConfiguration) TableName() string {
	return "account_configurations"
}

type SiteConfiguration struct {
	gorm.Model
	SiteID      uint            `gorm:"not null;index" json:"site_id"`
	ConfigKey   string          `gorm:"type:varchar(100);not null;index" json:"config_key"`
	ConfigValue json.RawMessage `gorm:"type:jsonb;not null;default:'true'" json:"config_value"`
	DeletedAt   *time.Time      `gorm:"index" json:"deleted_at"`
}

func (SiteConfiguration) TableName() string {
	return "site_configurations"
}

type DeviceConfiguration struct {
	gorm.Model
	DeviceID    uint            `gorm:"not null;uniqueIndex:uq_device_config_key" json:"device_id"`
	ConfigKey   string          `gorm:"type:varchar(100);not null;uniqueIndex:uq_device_config_key" json:"config_key"`
	ConfigValue json.RawMessage `gorm:"type:jsonb;not null;default:'true'" json:"config_value"`
	DeletedAt   *time.Time      `gorm:"index" json:"deleted_at"`
}

func (DeviceConfiguration) TableName() string {
	return "device_configurations"
}
