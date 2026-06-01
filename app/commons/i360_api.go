package commons

import (
	"context"
	"encoding/json"
	"fmt"
	"jfsentrytech/models/api"
	"jfsentrytech/shared"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/go-resty/resty/v2"
)

const (
	rateLimit           = 100
	bucketSize          = 100
	rateLimiterErrorMsg = "rate limiter error: %v"
)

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

type TokenInfo struct {
	token     string
	expiresAt time.Time
}

type I360API struct {
	Config    *Config
	Logger    *Logger
	Client    *resty.Client
	Limiter   *rate.Limiter
	TokenMu   sync.RWMutex
	TokenInfo *TokenInfo
}

func GetI360API(config *Config, logger *Logger) *I360API {
	client := resty.New()
	client.SetRetryCount(3).
		SetRetryWaitTime(5 * time.Second).
		SetRetryMaxWaitTime(20 * time.Second)

	client.AddRetryCondition(
		func(r *resty.Response, err error) bool {
			return r.StatusCode() == 401 || r.StatusCode() == 429
		},
	)

	limiter := rate.NewLimiter(rate.Limit(rateLimit/60.0), bucketSize)

	return &I360API{
		Config:    config,
		Logger:    logger,
		Client:    client,
		Limiter:   limiter,
		TokenInfo: &TokenInfo{},
	}
}

func (i *I360API) updateToken() error {
	i.TokenMu.Lock()
	defer i.TokenMu.Unlock()

	if i.TokenInfo.token != "" && time.Now().Before(i.TokenInfo.expiresAt) {
		return nil
	}

	client := resty.New()
	url := fmt.Sprintf("%s/auth/realms/insite360-users/protocol/openid-connect/token",
		strings.TrimRight(i.Config.I360Config.I360APIConfig.AuthURL, "/"))

	resp, err := client.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormData(map[string]string{
			"grant_type":    "password",
			"client_id":     i.Config.I360Config.I360APIConfig.ClientId,
			"client_secret": i.Config.I360Config.I360APIConfig.ClientSecret,
			"username":      i.Config.I360Config.I360APIConfig.UserName,
			"password":      i.Config.I360Config.I360APIConfig.Password,
			"scope":         i.Config.I360Config.I360APIConfig.Scope,
		}).
		Post(url)

	if err != nil {
		return fmt.Errorf("token update failed: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("token endpoint returned %d: %s", resp.StatusCode(), string(resp.Body()))
	}

	var authResponse AuthResponse
	if err := json.Unmarshal(resp.Body(), &authResponse); err != nil {
		return fmt.Errorf("token response: %w", err)
	}
	if authResponse.AccessToken == "" {
		return fmt.Errorf("token response missing access_token: %s", string(resp.Body()))
	}

	expiresIn := authResponse.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 300
	}
	i.TokenInfo = &TokenInfo{
		token:     authResponse.AccessToken,
		expiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}

	i.Client.SetAuthToken(authResponse.AccessToken)
	return nil
}

func (i *I360API) ensureFreshToken() error {
	i.TokenMu.RLock()
	if i.TokenInfo.token != "" && time.Now().Before(i.TokenInfo.expiresAt) {
		i.TokenMu.RUnlock()
		return nil
	}
	i.TokenMu.RUnlock()

	return i.updateToken()
}

func (i *I360API) GetWithAPIKey(endpoint string, apiKeyName, apiKeyValue string) (*resty.Response, error) {
	if err := i.Limiter.Wait(context.Background()); err != nil {
		return nil, fmt.Errorf(rateLimiterErrorMsg, err)
	}
	if err := i.ensureFreshToken(); err != nil {
		return nil, err
	}

	request := i.Client.R()
	if apiKeyName != "" && apiKeyValue != "" {
		request.SetHeader(apiKeyName, apiKeyValue)
	}

	return request.Get(i.Config.I360Config.I360APIConfig.URL + endpoint)
}

func (i *I360API) PostWithAPIKey(endpoint string, requestBody interface{}, apiKeyName, apiKeyValue string) (*resty.Response, error) {
	if err := i.Limiter.Wait(context.Background()); err != nil {
		return nil, fmt.Errorf(rateLimiterErrorMsg, err)
	}

	if err := i.ensureFreshToken(); err != nil {
		return nil, err
	}

	bodyMap, err := shared.StructToMap(requestBody)
	if err != nil {
		return nil, err
	}

	request := i.Client.R().SetBody(bodyMap)
	request.SetHeader("Content-Type", "application/json")
	request.SetHeader("Accept", "application/json")
	if apiKeyName != "" && apiKeyValue != "" {
		request.SetHeader(apiKeyName, apiKeyValue)
	}

	return request.Post(i.Config.I360Config.I360APIConfig.URL + endpoint)
}

func (i *I360API) GetSiteStateHistory(siteId int64, offset int64, limit int64, statuses ...string) ([]api.Device, error) {
	baseURL := fmt.Sprintf("/v1/dp/mirror/sites/%d/devices", siteId)

	params := fmt.Sprintf("offset=%d&limit=%d", offset, limit)

	if len(statuses) > 0 {
		statusFilters := make([]string, len(statuses))
		for j, status := range statuses {
			statusFilters[j] = fmt.Sprintf("status eq \"%s\"", status)
		}
		filter := strings.Join(statusFilters, " or ")
		filter = strings.ReplaceAll(filter, " ", "%20")
		filter = strings.ReplaceAll(filter, "\"", "%22")
		params += fmt.Sprintf("&filter=%s", filter)
	}

	url := baseURL + "?" + params

	resp, err := i.GetWithAPIKey(url, i.Config.I360Config.I360APIConfig.APIKeyName, i.Config.I360Config.I360APIConfig.APIKeyValue)
	if err != nil {
		return nil, fmt.Errorf("failed to get site state history: %v", err)
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get sites with status code: %d", resp.StatusCode())
	}

	var response *api.Response
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		i.Logger.Errorf("exception %v", err)
		return nil, err
	}

	return response.Data, nil
}

func (i *I360API) GetOrgStateHistory(orgId int64, offset int64, limit int64, filter string) ([]api.Device, int, error) {
	baseURL := fmt.Sprintf("/v1/dp/mirror/orgs/%d/devices", orgId)

	params := fmt.Sprintf("offset=%d&limit=%d", offset, limit)

	if strings.TrimSpace(filter) != "" {
		f := strings.ReplaceAll(filter, " ", "%20")
		f = strings.ReplaceAll(f, "\"", "%22")
		params += fmt.Sprintf("&filter=%s", f)
	}

	url := baseURL + "?" + params

	resp, err := i.GetWithAPIKey(url, i.Config.I360Config.I360APIConfig.APIKeyName, i.Config.I360Config.I360APIConfig.APIKeyValue)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get org devices state history: %v", err)
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, 0, fmt.Errorf("failed to get org devices state with status code: %d", resp.StatusCode())
	}

	var response *api.Response
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		i.Logger.Errorf("exception %v", err)
		return nil, 0, err
	}

	return response.Data, response.Metadata.Total, nil
}

func (i *I360API) SendWarmStartCommand(deviceIDs []string, retryCount, retryInterval int64) (*api.WarmStartOperation, error) {
	command := api.WarmStartCommand{
		Targets: api.WarmStartTargetSpec{
			TargetList: deviceIDs,
		},
		Retry: api.WarmStartRetrySpec{
			RetryCount:    retryCount,
			RetryInterval: retryInterval,
		},
	}

	apiKeyName := i.Config.I360Config.I360APIConfig.WarmStartAPIKeyName
	apiKeyValue := i.Config.I360Config.I360APIConfig.WarmStartAPIKeyValue

	if apiKeyName == "" || apiKeyValue == "" {
		apiKeyName = i.Config.I360Config.I360APIConfig.APIKeyName
		apiKeyValue = i.Config.I360Config.I360APIConfig.APIKeyValue
	}

	resp, err := i.PostWithAPIKey("/v1/cp/cmd/command/warmstart/dryrun", command, apiKeyName, apiKeyValue)
	if err != nil {
		return nil, fmt.Errorf("failed to send warm start command: %v", err)
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("warm start command failed with status code: %d, body: %s", resp.StatusCode(), string(resp.Body()))
	}

	var operation api.WarmStartOperation
	err = json.Unmarshal(resp.Body(), &operation)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal warm start response: %v", err)
	}

	return &operation, nil
}

func (i *I360API) GetWarmStartOperationStatus(operationID string) (*api.WarmStartOperation, error) {
	endpoint := fmt.Sprintf("/v1/cp/cmd/operations/%s", operationID)

	apiKeyName := i.Config.I360Config.I360APIConfig.WarmStartAPIKeyName
	apiKeyValue := i.Config.I360Config.I360APIConfig.WarmStartAPIKeyValue

	if apiKeyName == "" || apiKeyValue == "" {
		apiKeyName = i.Config.I360Config.I360APIConfig.APIKeyName
		apiKeyValue = i.Config.I360Config.I360APIConfig.APIKeyValue
	}

	resp, err := i.GetWithAPIKey(endpoint, apiKeyName, apiKeyValue)
	if err != nil {
		return nil, fmt.Errorf("failed to get warm start operation status: %v", err)
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get operation status with status code: %d", resp.StatusCode())
	}

	var operation api.WarmStartOperation
	err = json.Unmarshal(resp.Body(), &operation)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal operation response: %v", err)
	}

	return &operation, nil
}
