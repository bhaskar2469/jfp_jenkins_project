package commons

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"golang.org/x/time/rate"

	"github.com/go-resty/resty/v2"
)

const (
	ekosRateLimit  = 100
	ekosBucketSize = 100
)

type EKOSAPI struct {
	Config  *Config
	Logger  *Logger
	Client  *resty.Client
	Limiter *rate.Limiter
}

type EKOSResponse struct {
	Data interface{} `json:"data"`
}

func GetEKOSAPI(config *Config, logger *Logger) *EKOSAPI {
	client := resty.New()
	client.SetHeader("Authorization", "Bearer "+config.EKOSConfig.APIKey)
	client.SetHeader("Content-Type", "application/json")

	timeout, err := time.ParseDuration(config.EKOSConfig.Timeout)
	if err != nil {
		timeout = 30 * time.Second
	}
	client.SetTimeout(timeout)

	maxRetries, _ := strconv.Atoi(config.EKOSConfig.MaxRetries)
	retryDelay, _ := time.ParseDuration(config.EKOSConfig.RetryDelay)

	client.SetRetryCount(maxRetries).
		SetRetryWaitTime(retryDelay).
		SetRetryMaxWaitTime(retryDelay * 4)

	client.AddRetryCondition(
		func(r *resty.Response, err error) bool {
			return r.StatusCode() >= 500 || r.StatusCode() == 429 || r.StatusCode() == 408
		},
	)

	limiter := rate.NewLimiter(rate.Limit(ekosRateLimit/60.0), ekosBucketSize)

	return &EKOSAPI{
		Config:  config,
		Logger:  logger,
		Client:  client,
		Limiter: limiter,
	}
}

func (e *EKOSAPI) Get(endpoint string) ([]map[string]interface{}, int, error) {
	if err := e.Limiter.Wait(context.Background()); err != nil {
		return nil, 0, fmt.Errorf("rate limiter error: %v", err)
	}

	url := fmt.Sprintf("%s/%s", e.Config.EKOSConfig.BaseURL, endpoint)

	resp, err := e.Client.R().Get(url)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to make request: %w", err)
	}

	if resp.StatusCode() == 404 {
		e.Logger.Infof("API endpoint %s returned 404 (no data available)", endpoint)
		return []map[string]interface{}{}, 404, nil
	}

	if resp.StatusCode() == 403 {
		e.Logger.Infof("API endpoint %s returned 403 (insufficient permissions)", endpoint)
		return []map[string]interface{}{}, 403, nil
	}

	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, resp.StatusCode(), fmt.Errorf("API returned status %d %s", resp.StatusCode(), resp.String())
	}

	var records []map[string]interface{}

	var paginatedResult map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &paginatedResult); err == nil {
		if data, ok := paginatedResult["data"]; ok {
			if dataArray, ok := data.([]interface{}); ok {
				for _, item := range dataArray {
					if record, ok := item.(map[string]interface{}); ok {
						records = append(records, record)
					}
				}
				return records, resp.StatusCode(), nil
			}
		}
		return records, resp.StatusCode(), nil
	}

	var arrayResult []interface{}
	if err := json.Unmarshal(resp.Body(), &arrayResult); err == nil {
		for _, item := range arrayResult {
			if record, ok := item.(map[string]interface{}); ok {
				records = append(records, record)
			}
		}
		return records, resp.StatusCode(), nil
	}

	var objectResult map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &objectResult); err == nil {
		records = append(records, objectResult)
		return records, resp.StatusCode(), nil
	}

	return nil, 0, fmt.Errorf("failed to decode response: %w", err)
}

func (e *EKOSAPI) GetAllPages(endpoint string, fetchAllPages bool) ([]map[string]interface{}, int, error) {
	var allRecords []map[string]interface{}
	pageNumber := 1
	pageSize := 500

	for {
		if err := e.Limiter.Wait(context.Background()); err != nil {
			return nil, 0, fmt.Errorf("rate limiter error: %v", err)
		}

		url := fmt.Sprintf("%s/%s?page[number]=%d&page[size]=%d", e.Config.EKOSConfig.BaseURL, endpoint, pageNumber, pageSize)

		resp, err := e.Client.R().Get(url)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to make request: %w", err)
		}

		if resp.StatusCode() == 404 {
			e.Logger.Infof("API endpoint %s returned 404 (no data available)", endpoint)
			return []map[string]interface{}{}, 404, nil
		}

		if resp.StatusCode() == 403 {
			e.Logger.Infof("API endpoint %s returned 403 (insufficient permissions)", endpoint)
			return []map[string]interface{}{}, 403, nil
		}

		if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
			return nil, resp.StatusCode(), fmt.Errorf("API returned status %d %s", resp.StatusCode(), resp.String())
		}

		var pageRecords []map[string]interface{}
		var meta map[string]interface{}
		var lastPage int

		var paginatedResult map[string]interface{}
		if err := json.Unmarshal(resp.Body(), &paginatedResult); err == nil {
			if data, ok := paginatedResult["data"]; ok {
				if dataArray, ok := data.([]interface{}); ok {
					for _, item := range dataArray {
						if record, ok := item.(map[string]interface{}); ok {
							pageRecords = append(pageRecords, record)
						}
					}
				}
			}

			if metaData, ok := paginatedResult["meta"]; ok {
				if metaMap, ok := metaData.(map[string]interface{}); ok {
					meta = metaMap
					if lastPageFloat, ok := metaMap["last_page"].(float64); ok {
						lastPage = int(lastPageFloat)
					}
				}
			}
		}

		if len(pageRecords) == 0 {
			var arrayResult []interface{}
			if err := json.Unmarshal(resp.Body(), &arrayResult); err == nil {
				for _, item := range arrayResult {
					if record, ok := item.(map[string]interface{}); ok {
						pageRecords = append(pageRecords, record)
					}
				}
			} else {
				var objectResult map[string]interface{}
				if err := json.Unmarshal(resp.Body(), &objectResult); err == nil {
					pageRecords = append(pageRecords, objectResult)
				}
			}
		}

		allRecords = append(allRecords, pageRecords...)

		if meta != nil {
			e.Logger.Infof("Fetched page %d/%d for %s: %d records (total so far: %d)",
				pageNumber, lastPage, endpoint, len(pageRecords), len(allRecords))
		}

		if !fetchAllPages || len(pageRecords) == 0 || (lastPage > 0 && pageNumber >= lastPage) {
			break
		}

		pageNumber++
	}

	return allRecords, 200, nil
}

func (e *EKOSAPI) GetATGDeliveries() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.GetAllPages("fuel-sites/atg-deliveries", true)
	return records, statusCode, err
}

func (e *EKOSAPI) GetBulkFuelDeliveries() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.GetAllPages("bulk-fuel/deliveries", true)
	return records, statusCode, err
}

func (e *EKOSAPI) GetFuelPrices() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.GetAllPages("fuel-sites/fuel-prices", true)
	return records, statusCode, err
}

func (e *EKOSAPI) GetInventoryReadings() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.GetAllPages("fuel-sites/inventory-readings", true)
	return records, statusCode, err
}

func (e *EKOSAPI) GetTransactions() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.GetAllPages("transactions", true)
	return records, statusCode, err
}

func (e *EKOSAPI) GetUserInfo() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.Get("userinfo")
	return records, statusCode, err
}

func (e *EKOSAPI) HealthCheck() ([]map[string]interface{}, int, error) {
	records, statusCode, err := e.Get("check")
	return records, statusCode, err
}
