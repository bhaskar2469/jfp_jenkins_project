package commons

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"jfsentrytech/models/portal"

	"github.com/go-resty/resty/v2"
	"golang.org/x/net/html"
)

type I360Portal struct {
	Config  *Config
	Logger  *Logger
	Elastic *Elastic
	Client  *resty.Client
}

func GetI360Portal(config *Config, logger *Logger, elastic *Elastic) *I360Portal {
	client := resty.New()
	return &I360Portal{
		Config:  config,
		Logger:  logger,
		Elastic: elastic,
		Client:  client,
	}
}

func (i *I360Portal) Login() error {
	url := i.Config.I360Config.I360PortalConfig.URL

	resp, err := i.Client.R().Get(url)
	if err != nil {
		return err
	}

	url, err = i.GetFormActionURL(resp)
	if err != nil {
		return err
	}

	data := map[string]string{
		"username": i.Config.I360Config.I360PortalConfig.Username,
		"password": i.Config.I360Config.I360PortalConfig.Password,
		"login":    "LOG IN^",
	}

	resp, err = i.Client.R().
		SetFormData(data).
		Post(url)

	if err != nil {
		return err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return fmt.Errorf("login failed with status code: %d", resp.StatusCode())
	}

	url = fmt.Sprintf("%s/cloud-ui/portal/apps/remote-management", i.Config.I360Config.I360PortalConfig.URL)

	resp, err = i.Client.R().Get(url)
	if err != nil {
		return err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return fmt.Errorf("failed to land on remote-management with status code: %d", resp.StatusCode())
	}

	return nil
}

func (i *I360Portal) GetFormActionURL(resp *resty.Response) (string, error) {
	doc, err := html.Parse(strings.NewReader(resp.String()))
	if err != nil {
		return "", err
	}

	var formActionURL string
	var formDetails map[string]interface{}

	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "form" {
			formDetails = i.GetFormDetails(n)
			formActionURL = formDetails["action"].(string)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	return formActionURL, nil
}

func (i *I360Portal) GetFormDetails(form *html.Node) map[string]interface{} {
	details := make(map[string]interface{})
	action, _ := getAttr(form, "action")
	method, _ := getAttr(form, "method")
	var inputs []map[string]string

	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "input" {
			input := make(map[string]string)
			inputType, _ := getAttr(n, "type")
			inputName, _ := getAttr(n, "name")
			inputValue, _ := getAttr(n, "value")
			input["type"] = inputType
			input["name"] = inputName
			input["value"] = inputValue
			inputs = append(inputs, input)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(form)

	details["action"] = action
	details["method"] = method
	details["inputs"] = inputs
	return details
}

func (i *I360Portal) GetSiteGroups() ([]portal.SiteGroup, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/group/load-group-list?from=0&isAscOrder=true&keyName=site&limit=50&sortBy=groupName", i.Config.I360Config.I360PortalConfig.URL)

	resp, err := i.Client.R().
		Get(url)

	if err != nil {
		return nil, err
	}

	var response *portal.SiteGroupsResponse
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		return nil, err
	}

	siteGroups := response.Objects.SiteGroups

	return siteGroups, nil
}

func (i *I360Portal) GetSiteTopology(siteId string) (*portal.SiteTopologyResponse, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/device/site-topology?siteId=%s&showInternalAdminViewData=true", i.Config.I360Config.I360PortalConfig.URL, siteId)

	resp, err := i.Client.R().
		Get(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get sites with status code: %d", resp.StatusCode())
	}

	var response *portal.SiteTopologyResponse
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (i *I360Portal) GetSites(siteIds string) ([]portal.Site, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/site-v2/sites-by-post", i.Config.I360Config.I360PortalConfig.URL)

	pageSize := 1000

	resp, err := i.Client.R().
		SetBody(portal.SiteRequest{
			PageSize: &pageSize,
			SiteId:   &siteIds,
		}).
		Post(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get sites with status code: %d", resp.StatusCode())
	}

	var response *portal.SiteResponse
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		return nil, err
	}

	siteList := response.Result.SiteList

	return siteList, nil
}

func (i *I360Portal) GetDevices(siteID int) ([]portal.Device, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/device-v2/sites/%s/devices", i.Config.I360Config.I360PortalConfig.URL, strconv.Itoa(siteID))

	resp, err := i.Client.R().
		Get(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get devices with status code: %d", resp.StatusCode())
	}

	var result portal.DeviceResponse
	err = json.Unmarshal(resp.Body(), &result)
	if err != nil {
		return nil, err
	}

	return result.Devices, nil
}

func (i *I360Portal) GetSoftwareVersions(deviceId int) ([]portal.SoftwareVersion, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/device/load-software-components", i.Config.I360Config.I360PortalConfig.URL)

	resp, err := i.Client.R().
		SetBody(map[string]string{
			"deviceIds": strconv.Itoa(deviceId),
		}).
		Post(url)

	if err != nil {
		return nil, err
	}

	var result *portal.ComponentResponse
	err = json.Unmarshal(resp.Body(), &result)
	if err != nil {
		i.Logger.logger.Info(resp.String())
		return nil, err
	}

	softwareVersions := result.Objects.SoftwareVersions

	return softwareVersions, nil
}

func (i *I360Portal) GetDeviceStatus(devices map[string]interface{}) (map[string]interface{}, error) {
	status := make(map[string]interface{})
	url := fmt.Sprintf("%s/cloud-ui/action/device/statuses-with-post", i.Config.I360Config.I360PortalConfig.URL)

	resp, err := i.Client.R().
		SetBody(devices).
		Post(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get device status with status code: %d", resp.StatusCode())
	}

	for _, device := range resp.Result().([]interface{}) {
		deviceMap := device.(map[string]interface{})
		status[deviceMap["deviceId"].(string)] = deviceMap
	}

	return status, nil
}

func (i *I360Portal) GetDeviceEvents(deviceID, startTime, endTime, fromPos string) (interface{}, error) {
	url := fmt.Sprintf("%s/cloud-ui/action/device/%s/cloud-interaction?excludeFromTimestamp=true&includeSearchQuery=&excludeSearchQuery=&selectedEventType=all&from=%s", i.Config.I360Config.I360PortalConfig.URL, deviceID, fromPos)
	if startTime != "" && endTime != "" {
		url += fmt.Sprintf("&fromTimestamp=%s&toTimestamp=%s", startTime, endTime)
	}

	resp, err := i.Client.R().
		Get(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get device events with status code: %d", resp.StatusCode())
	}

	return resp.Result(), nil
}

func getAttr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}
