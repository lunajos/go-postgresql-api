package sinch

import (
	"fmt"
	"net/url"
	"path"
)

// Region represents a Sinch API region
type Region string

const (
	// RegionUS represents the US region
	RegionUS Region = "us"
	// RegionEU represents the EU region
	RegionEU Region = "eu"
)

// DefaultRegion is the default region to use if none is specified
const DefaultRegion = RegionUS

// BaseURLs for different regions
var BaseURLs = map[Region]string{
	RegionUS: "https://us.sms.api.sinch.com",
	RegionEU: "https://eu.sms.api.sinch.com",
}

// APIVersion is the current Sinch SMS API version
const APIVersion = "v1"

// Endpoint represents a Sinch API endpoint
type Endpoint struct {
	BaseURL *url.URL
	Path    string
}

// NewEndpoint creates a new endpoint with the given base URL and path
func NewEndpoint(baseURL *url.URL, endpointPath string) *Endpoint {
	return &Endpoint{
		BaseURL: baseURL,
		Path:    endpointPath,
	}
}

// URL returns the full URL for the endpoint
func (e *Endpoint) URL() string {
	u := *e.BaseURL
	u.Path = path.Join(u.Path, e.Path)
	return u.String()
}

// GetBaseURL returns the base URL for the given region
func GetBaseURL(region Region) (*url.URL, error) {
	baseURLStr, ok := BaseURLs[region]
	if !ok {
		return nil, fmt.Errorf("invalid region: %s", region)
	}
	
	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}
	
	return baseURL, nil
}

// GetSendSMSEndpoint returns the endpoint for sending SMS
func GetSendSMSEndpoint(baseURL *url.URL) *Endpoint {
	return NewEndpoint(baseURL, fmt.Sprintf("/%s/sms", APIVersion))
}

// GetBatchSMSEndpoint returns the endpoint for sending batch SMS
func GetBatchSMSEndpoint(baseURL *url.URL) *Endpoint {
	return NewEndpoint(baseURL, fmt.Sprintf("/%s/batches", APIVersion))
}

// GetSMSStatusEndpoint returns the endpoint for checking SMS status
func GetSMSStatusEndpoint(baseURL *url.URL, batchID string) *Endpoint {
	return NewEndpoint(baseURL, fmt.Sprintf("/%s/batches/%s", APIVersion, batchID))
}

// GetDeliveryReportEndpoint returns the endpoint for getting delivery reports
func GetDeliveryReportEndpoint(baseURL *url.URL, batchID string) *Endpoint {
	return NewEndpoint(baseURL, fmt.Sprintf("/%s/batches/%s/delivery_report", APIVersion, batchID))
}

// GetInboundEndpoint returns the endpoint for receiving inbound messages
func GetInboundEndpoint(baseURL *url.URL) *Endpoint {
	return NewEndpoint(baseURL, fmt.Sprintf("/%s/inbounds", APIVersion))
}
