package commons

import (
	"encoding/json"
	"fmt"
	"time"

	"jfsentrytech/models/vorex"
	"jfsentrytech/shared"

	"github.com/go-resty/resty/v2"
)

type Vorex struct {
	Config *Config
	Logger *Logger
	Client *resty.Client
	Cache  *Cache
}

var authResponse *vorex.AuthResponse

func GetVorex(config *Config, logger *Logger) *Vorex {
	client := resty.New()
	client.SetRetryCount(3).SetRetryWaitTime(5 * time.Second).SetRetryMaxWaitTime(20 * time.Second)
	client.AddRetryCondition(
		func(r *resty.Response, err error) bool {
			return r.StatusCode() == 401
		},
	)
	cache := NewCache(5 * time.Minute)
	return &Vorex{
		Config: config,
		Logger: logger,
		Client: client,
		Cache:  cache,
	}
}

func (i *Vorex) updateToken() error {
	resp, err := resty.New().R().
		SetHeader("Content-Type", "multipart/form-data").
		SetHeader("Accept", "text/plain").
		SetFormData(map[string]string{
			"GrantType": "password",
			"UserName":  i.Config.VorexConfig.Username,
			"Password":  i.Config.VorexConfig.Password,
			"Tenant":    i.Config.VorexConfig.Tenant,
		}).
		SetResult(vorex.AuthResponse{}).
		Post(fmt.Sprintf("%s/v2/security/authenticate", i.Config.VorexConfig.URL))

	if err != nil {
		return err
	}
	authResponse = resp.Result().(*vorex.AuthResponse)
	if !authResponse.Success {
		return err
	}
	i.Client.SetAuthToken(authResponse.Result.AccessToken)
	return nil
}

func (i *Vorex) ensureFreshToken() error {
	if authResponse == nil || time.Now().After(authResponse.Result.AccessTokenExpireOn) {
		i.Logger.logger.Info("token expired, fetching new token...")
		return i.updateToken()
	}
	return nil
}

func (i *Vorex) Get(endpoint string) (*resty.Response, error) {
	if err := i.ensureFreshToken(); err != nil {
		return nil, err
	}
	return i.Client.R().Get(i.Config.VorexConfig.URL + endpoint)
}

func (i *Vorex) Post(endpoint string, requestBody interface{}) (*resty.Response, error) {
	if err := i.ensureFreshToken(); err != nil {
		return nil, err
	}

	bodyMap, err := shared.StructToMap(requestBody)
	if err != nil {
		return nil, err
	}

	return i.Client.R().
		SetBody(bodyMap).
		Post(i.Config.VorexConfig.URL + endpoint)
}

func (i *Vorex) Put(endpoint string, requestBody interface{}) (*resty.Response, error) {
	if err := i.ensureFreshToken(); err != nil {
		return nil, err
	}

	bodyMap, err := shared.StructToMap(requestBody)
	if err != nil {
		return nil, err
	}

	return i.Client.R().
		SetBody(bodyMap).
		Put(i.Config.VorexConfig.URL + endpoint)
}

func (i *Vorex) GetAssignee() string {
	return i.Config.VorexConfig.Assignee
}

func (i *Vorex) GetAccounts() (*[]vorex.Account, error) {
	cacheKey := "accounts"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.Account), nil
	}
	var result *[]vorex.Account
	resp, err := i.Get("/v2/crm/accounts/summary")
	if err == nil && resp.StatusCode() == 200 {
		var accResp *vorex.AccountsResponse
		err = json.Unmarshal(resp.Body(), &accResp)
		if err == nil && accResp.Success {
			result = &accResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetQueues() (*[]vorex.Queue, error) {
	cacheKey := "queues"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.Queue), nil
	}
	var result *[]vorex.Queue
	resp, err := i.Get("/v2/system/queues/lookup")
	if err == nil && resp.StatusCode() == 200 {
		var queueResp *vorex.QueueResponse
		err = json.Unmarshal(resp.Body(), &queueResp)
		if err == nil && queueResp.Success {
			result = &queueResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetLocations(accountId int) (*[]vorex.LocationDetail, error) {
	cacheKey := fmt.Sprintf("account_locations_%d", accountId)
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.LocationDetail), nil
	}
	var result *[]vorex.LocationDetail
	url := fmt.Sprintf("/v2/crm/accounts/%d/locations/lookup", accountId)
	resp, err := i.Get(url)
	if err == nil && resp.StatusCode() == 200 {
		var locLookupResp *vorex.LocationLookupResponse
		err = json.Unmarshal(resp.Body(), &locLookupResp)
		if err == nil && locLookupResp.Success {
			result = &locLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetTicketTypes() (*[]vorex.TicketType, error) {
	cacheKey := "ticket_types"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.TicketType), nil
	}
	var result *[]vorex.TicketType
	resp, err := i.Get("/v2/system/tenantlookup/ticketType")
	if err == nil && resp.StatusCode() == 200 {
		var ttLookupResp *vorex.TicketTypeLookupResponse
		err = json.Unmarshal(resp.Body(), &ttLookupResp)
		if err == nil && ttLookupResp.Success {
			result = &ttLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetAssignees() (*[]vorex.Assignee, error) {
	cacheKey := "asignees"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.Assignee), nil
	}
	var result *[]vorex.Assignee
	resp, err := i.Get("/v2/hr/assignees/lookup")
	if err == nil && resp.StatusCode() == 200 {
		var asgneLookupResp *vorex.AssigneeLookupResponse
		err = json.Unmarshal(resp.Body(), &asgneLookupResp)
		if err == nil && asgneLookupResp.Success {
			result = &asgneLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetSLAs() (*[]vorex.SLA, error) {
	cacheKey := "slas"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.SLA), nil
	}
	var result *[]vorex.SLA
	resp, err := i.Get("/v2/system/slas/lookup")
	if err == nil && resp.StatusCode() == 200 {
		var slasLookupResp *vorex.SLALookupResponse
		err = json.Unmarshal(resp.Body(), &slasLookupResp)
		if err == nil && slasLookupResp.Success {
			result = &slasLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetPriorities() (*[]vorex.Priority, error) {
	cacheKey := "priorities"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.Priority), nil
	}
	var result *[]vorex.Priority
	resp, err := i.Get("/v2/system/priorities/lookup")
	if err == nil && resp.StatusCode() == 200 {
		var prioritiesLookupResp *vorex.PriorityLookupResponse
		err = json.Unmarshal(resp.Body(), &prioritiesLookupResp)
		if err == nil && prioritiesLookupResp.Success {
			result = &prioritiesLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) GetStatuses() (*[]vorex.Status, error) {
	cacheKey := "statuses"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.Status), nil
	}
	var result *[]vorex.Status
	resp, err := i.Get("/v2/system/statuses/lookup")
	if err == nil && resp.StatusCode() == 200 {
		var statusesLookupResp *vorex.StatusResponse
		err = json.Unmarshal(resp.Body(), &statusesLookupResp)
		if err == nil && statusesLookupResp.Success {
			result = &statusesLookupResp.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}

func (i *Vorex) CreateTicket(ticketRequest vorex.TicketRequest) (*vorex.TicketDetails, error) {
	var result *vorex.TicketDetails
	resp, err := i.Post("/v2/servicedesk/tickets", ticketRequest)
	if resp.StatusCode() == 201 {
		var ticketResponse *vorex.TicketResponse
		err = json.Unmarshal(resp.Body(), &ticketResponse)
		if err == nil && ticketResponse.Success {
			result = &ticketResponse.Result
		}
	} else if err == nil {
		err = fmt.Errorf("status: %d, message: %s", resp.StatusCode(), resp.Body())
	}
	return result, err
}

func (i *Vorex) UpdateTicket(ticketId int, ticketRequest vorex.TicketRequest) (*vorex.TicketDetails, error) {
	var result *vorex.TicketDetails
	resp, err := i.Put(fmt.Sprintf("/v2/servicedesk/tickets/%d", ticketId), ticketRequest)
	if resp.StatusCode() == 200 {
		var ticketResponse *vorex.TicketResponse
		err = json.Unmarshal(resp.Body(), &ticketResponse)
		if err == nil && ticketResponse.Success {
			result = &ticketResponse.Result
		}
	} else if err == nil {
		err = fmt.Errorf("status: %d, message: %s", resp.StatusCode(), resp.Body())
	}
	return result, err
}

func (i *Vorex) GetCustomFields() (*[]vorex.CustomField, error) {
	cacheKey := "custom_fields"
	if cachedData, found := i.Cache.Get(cacheKey); found {
		return cachedData.(*[]vorex.CustomField), nil
	}
	var result *[]vorex.CustomField
	resp, err := i.Get("/v2/system/customFields/22")
	if err == nil && resp.StatusCode() == 200 {
		var customFieldResponse *vorex.CustomFieldResponse
		err = json.Unmarshal(resp.Body(), &customFieldResponse)
		if err == nil && customFieldResponse.Success {
			result = &customFieldResponse.Result
			i.Cache.Set(cacheKey, result)
		}
	}
	return result, err
}
