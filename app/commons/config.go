package commons

import (
	"encoding/json"
	"fmt"
	dmodels "jfsentrytech/models/db"
	"time"

	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type Config struct {
	I360Config       I360Config
	ElasticConfig    ElasticConfig
	MonitoringConfig MonitoringConfig
	DBConfig         DBConfig
	VorexConfig      VorexConfig
	KinesisConfig    KinesisConfig
	EKOSConfig       EKOSConfig
	S3Config         S3Config
	AthenaConfig     AthenaConfig
}

type I360Config struct {
	I360PortalConfig I360PortalConfig
	I360APIConfig    I360APIConfig
}

type I360PortalConfig struct {
	Username string
	Password string
	URL      string
}

type I360APIConfig struct {
	AuthURL              string
	ClientId             string
	ClientSecret         string
	UserName             string
	Password             string
	URL                  string
	APIKeyName           string
	APIKeyValue          string
	WarmStartAPIKeyName  string
	WarmStartAPIKeyValue string
	Scope                string
}

type ElasticConfig struct {
	Username string
	Password string
	URL      string
	Cert     string
	CloudID  string
}

type MonitoringConfig struct {
	TeamsChannelWebhook  string
	MaxErrors            string
	AlertIntervalMinutes string
	UpLogIntervalMinutes string
}

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DB       string
}

type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DB       string
	Schema   string
}

type DBConfig struct {
	MySQL    MySQLConfig
	Postgres PostgresConfig
}

type VorexConfig struct {
	Username string
	Password string
	URL      string
	Tenant   string
	Assignee string
}

type KinesisConfig struct {
	StreamName   string
	AWSRegion    string
	AWSAccessKey string
	AWSSecretKey string
}

type EKOSConfig struct {
	BaseURL          string
	APIKey           string
	Timeout          string
	MaxRetries       string
	RetryDelay       string
	MaxEmptyAttempts string
	PollInterval     string
}

type S3Config struct {
	AWSRegion    string
	AWSAccessKey string
	AWSSecretKey string
	EndpointURL  string
}

type AthenaConfig struct {
	AWSRegion           string
	AWSAccessKey        string
	AWSSecretKey        string
	Database            string
	WorkOrdersTable     string
	WorkOrderLinesTable string
	OutputLocation      string
}

func GetConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("ini")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	config := &Config{
		I360Config: I360Config{
			I360PortalConfig: I360PortalConfig{
				Username: viper.GetString("insite_360_portal.username"),
				Password: viper.GetString("insite_360_portal.password"),
				URL:      viper.GetString("insite_360_portal.url"),
			},
			I360APIConfig: I360APIConfig{
				AuthURL:              viper.GetString("insite_360_api.auth_url"),
				ClientId:             viper.GetString("insite_360_api.client_id"),
				ClientSecret:         viper.GetString("insite_360_api.client_secret"),
				UserName:             viper.GetString("insite_360_api.username"),
				Password:             viper.GetString("insite_360_api.password"),
				URL:                  viper.GetString("insite_360_api.url"),
				APIKeyName:           viper.GetString("insite_360_api.api_key_name"),
				APIKeyValue:          viper.GetString("insite_360_api.api_key_value"),
				WarmStartAPIKeyName:  viper.GetString("insite_360_api.warm_start_api_key_name"),
				WarmStartAPIKeyValue: viper.GetString("insite_360_api.warm_start_api_key_value"),
				Scope:                viper.GetString("insite_360_api.scope"),
			},
		},
		ElasticConfig: ElasticConfig{
			Username: viper.GetString("elastic.username"),
			Password: viper.GetString("elastic.password"),
			URL:      viper.GetString("elastic.url"),
			Cert:     viper.GetString("elastic.cert"),
			CloudID:  viper.GetString("elastic.cloud_id"),
		},
		MonitoringConfig: MonitoringConfig{
			TeamsChannelWebhook:  viper.GetString("monitoring.teams_channel_webhook"),
			MaxErrors:            viper.GetString("monitoring.max_errors"),
			AlertIntervalMinutes: viper.GetString("monitoring.alert_interval_minutes"),
			UpLogIntervalMinutes: viper.GetString("monitoring.up_log_interval_minutes"),
		},
		DBConfig: DBConfig{
			MySQL: MySQLConfig{
				Host:     viper.GetString("mysql.host"),
				Port:     viper.GetInt("mysql.port"),
				User:     viper.GetString("mysql.user"),
				Password: viper.GetString("mysql.password"),
				DB:       viper.GetString("mysql.db"),
			},
			Postgres: PostgresConfig{
				Host:     viper.GetString("postgres.host"),
				Port:     viper.GetInt("postgres.port"),
				User:     viper.GetString("postgres.user"),
				Password: viper.GetString("postgres.password"),
				DB:       viper.GetString("postgres.db"),
				Schema:   viper.GetString("postgres.schema"),
			},
		},
		VorexConfig: VorexConfig{
			Username: viper.GetString("vorex.username"),
			Password: viper.GetString("vorex.password"),
			URL:      viper.GetString("vorex.url"),
			Tenant:   viper.GetString("vorex.tenant"),
			Assignee: viper.GetString("vorex.assignee"),
		},
		KinesisConfig: KinesisConfig{
			StreamName:   viper.GetString("kinesis.stream_name"),
			AWSRegion:    viper.GetString("kinesis.aws_region"),
			AWSAccessKey: viper.GetString("kinesis.aws_access_key"),
			AWSSecretKey: viper.GetString("kinesis.aws_secret_key"),
		},
		EKOSConfig: EKOSConfig{
			BaseURL:          viper.GetString("ekos.base_url"),
			APIKey:           viper.GetString("ekos.api_key"),
			Timeout:          viper.GetString("ekos.timeout"),
			MaxRetries:       viper.GetString("ekos.max_retries"),
			RetryDelay:       viper.GetString("ekos.retry_delay"),
			MaxEmptyAttempts: viper.GetString("ekos.max_empty_attempts"),
			PollInterval:     viper.GetString("ekos.poll_interval"),
		},
		S3Config: S3Config{
			AWSRegion:    viper.GetString("s3.aws_region"),
			AWSAccessKey: viper.GetString("s3.aws_access_key"),
			AWSSecretKey: viper.GetString("s3.aws_secret_key"),
			EndpointURL:  viper.GetString("s3.endpoint_url"),
		},
		AthenaConfig: AthenaConfig{
			AWSRegion:           viper.GetString("athena.aws_region"),
			AWSAccessKey:        viper.GetString("athena.aws_access_key"),
			AWSSecretKey:        viper.GetString("athena.aws_secret_key"),
			Database:            viper.GetString("athena.database"),
			WorkOrdersTable:     viper.GetString("athena.work_orders_table"),
			WorkOrderLinesTable: viper.GetString("athena.work_order_lines_table"),
			OutputLocation:      viper.GetString("athena.output_location"),
		},
	}

	return config, nil
}

type EntityConfigurations interface {
	GetSiteConfigRaw(siteID uint, accountID uint, configKey string) (json.RawMessage, error)
	GetSiteConfigBool(siteID uint, accountID uint, configKey string, defaultValue bool) (bool, error)
	GetSiteConfigString(siteID uint, accountID uint, configKey string, defaultValue string) (string, error)
	GetSiteConfigInt(siteID uint, accountID uint, configKey string, defaultValue int) (int, error)
	GetSiteConfigFloat(siteID uint, accountID uint, configKey string, defaultValue float64) (float64, error)
	GetSiteConfigJSON(siteID uint, accountID uint, configKey string, target interface{}) error
}

type DBEntityConfigurations struct {
	db    *DB
	cache *Cache
}

func NewDBEntityConfigurations(db *DB) EntityConfigurations {
	return &DBEntityConfigurations{
		db:    db,
		cache: NewCache(10 * time.Minute),
	}
}

func cacheKey(siteID uint, accountID uint, configKey string) string {
	return fmt.Sprintf("%d:%d:%s", siteID, accountID, configKey)
}

const (
	ConfigKeyAllowWarmStart  = "allow_warm_start"
	ConfigKeyAllowMonitoring = "allow_monitoring"
)

func (c *DBEntityConfigurations) GetSiteConfigRaw(siteID uint, accountID uint, configKey string) (json.RawMessage, error) {
	key := cacheKey(siteID, accountID, configKey)
	if cached, ok := c.cache.Get(key); ok {
		if rawMsg, ok := cached.(json.RawMessage); ok {
			return rawMsg, nil
		}
	}

	var siteConfig dmodels.SiteConfiguration
	err := c.db.ORM.
		Where("site_id = ? AND config_key = ? AND deleted_at IS NULL", siteID, configKey).
		First(&siteConfig).Error

	if err == nil {
		c.cache.Set(key, siteConfig.ConfigValue)
		return siteConfig.ConfigValue, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if accountID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var accountConfig dmodels.AccountConfiguration
	err = c.db.ORM.
		Where("account_id = ? AND config_key = ? AND deleted_at IS NULL", accountID, configKey).
		First(&accountConfig).Error

	if err == nil {
		c.cache.Set(key, accountConfig.ConfigValue)
		return accountConfig.ConfigValue, nil
	}

	return nil, err
}

func (c *DBEntityConfigurations) GetSiteConfigBool(siteID uint, accountID uint, configKey string, defaultValue bool) (bool, error) {
	rawValue, err := c.GetSiteConfigRaw(siteID, accountID, configKey)
	if err == gorm.ErrRecordNotFound {
		return defaultValue, nil
	}
	if err != nil {
		return defaultValue, err
	}

	var boolValue bool
	if err := json.Unmarshal(rawValue, &boolValue); err == nil {
		return boolValue, nil
	}

	var stringValue string
	if err := json.Unmarshal(rawValue, &stringValue); err == nil {
		return stringValue == "true", nil
	}

	return defaultValue, nil
}

func (c *DBEntityConfigurations) GetSiteConfigString(siteID uint, accountID uint, configKey string, defaultValue string) (string, error) {
	rawValue, err := c.GetSiteConfigRaw(siteID, accountID, configKey)
	if err == gorm.ErrRecordNotFound {
		return defaultValue, nil
	}
	if err != nil {
		return defaultValue, err
	}

	var stringValue string
	if err := json.Unmarshal(rawValue, &stringValue); err == nil {
		return stringValue, nil
	}

	return defaultValue, nil
}

func (c *DBEntityConfigurations) GetSiteConfigInt(siteID uint, accountID uint, configKey string, defaultValue int) (int, error) {
	rawValue, err := c.GetSiteConfigRaw(siteID, accountID, configKey)
	if err == gorm.ErrRecordNotFound {
		return defaultValue, nil
	}
	if err != nil {
		return defaultValue, err
	}

	var intValue int
	if err := json.Unmarshal(rawValue, &intValue); err == nil {
		return intValue, nil
	}

	var floatValue float64
	if err := json.Unmarshal(rawValue, &floatValue); err == nil {
		return int(floatValue), nil
	}

	return defaultValue, nil
}

func (c *DBEntityConfigurations) GetSiteConfigFloat(siteID uint, accountID uint, configKey string, defaultValue float64) (float64, error) {
	rawValue, err := c.GetSiteConfigRaw(siteID, accountID, configKey)
	if err == gorm.ErrRecordNotFound {
		return defaultValue, nil
	}
	if err != nil {
		return defaultValue, err
	}

	var floatValue float64
	if err := json.Unmarshal(rawValue, &floatValue); err == nil {
		return floatValue, nil
	}

	var intValue int
	if err := json.Unmarshal(rawValue, &intValue); err == nil {
		return float64(intValue), nil
	}

	return defaultValue, nil
}

func (c *DBEntityConfigurations) GetSiteConfigJSON(siteID uint, accountID uint, configKey string, target interface{}) error {
	rawValue, err := c.GetSiteConfigRaw(siteID, accountID, configKey)
	if err != nil {
		return err
	}

	return json.Unmarshal(rawValue, target)
}

func IsWarmStartAllowed(configs EntityConfigurations, siteID uint, accountID uint) (bool, error) {
	return configs.GetSiteConfigBool(siteID, accountID, ConfigKeyAllowWarmStart, true)
}

func IsMonitoringAllowed(configs EntityConfigurations, siteID uint, accountID uint) (bool, error) {
	return configs.GetSiteConfigBool(siteID, accountID, ConfigKeyAllowMonitoring, true)
}
