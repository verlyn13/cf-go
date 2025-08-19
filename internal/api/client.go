package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/verlyn13/cf-go/internal/config"
)

const (
	BaseURL = "https://api.cloudflare.com/client/v4"
)

// Client is the Cloudflare API client
type Client struct {
	config     *config.Config
	httpClient *http.Client
	verbose    bool
	debug      bool
}

// NewClient creates a new Cloudflare API client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		verbose: os.Getenv("CF_VERBOSE") != "",
		debug:   os.Getenv("CF_DEBUG") != "",
	}
}

// SetVerbose enables verbose output
func (c *Client) SetVerbose(v bool) {
	c.verbose = v
}

// SetDebug enables debug output
func (c *Client) SetDebug(d bool) {
	c.debug = d
}

// Response is the generic Cloudflare API response
type Response struct {
	Success  bool              `json:"success"`
	Errors   []ResponseError   `json:"errors"`
	Messages []ResponseMessage `json:"messages"`
	Result   json.RawMessage   `json:"result"`
}

// ResponseError represents an API error
type ResponseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ResponseMessage represents an API message
type ResponseMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Zone represents a Cloudflare zone
type Zone struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	NameServers []string `json:"name_servers"`
	Plan        struct {
		Name string `json:"name"`
	} `json:"plan"`
}

// DNSRecord represents a DNS record
type DNSRecord struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`
	Name     string      `json:"name"`
	Content  string      `json:"content"`
	TTL      int         `json:"ttl"`
	Proxied  bool        `json:"proxied"`
	Priority *int        `json:"priority,omitempty"`
	Data     interface{} `json:"data,omitempty"`
}

// Worker represents a Cloudflare Worker
type Worker struct {
	ID         string    `json:"id"`
	CreatedOn  time.Time `json:"created_on"`
	ModifiedOn time.Time `json:"modified_on"`
}

// request makes an API request
func (c *Client) request(method, endpoint string, body interface{}) (*Response, error) {
	url := fmt.Sprintf("%s/%s", BaseURL, endpoint)

	// Verbose logging
	if c.verbose {
		fmt.Fprintf(os.Stderr, "[VERBOSE] API Request: %s %s\n", method, endpoint)
	}

	var reqBody io.Reader
	var jsonBody []byte
	if body != nil {
		var err error
		jsonBody, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)

		if c.debug && len(jsonBody) > 0 {
			fmt.Fprintf(os.Stderr, "[DEBUG] Request Body: %s\n", string(jsonBody))
		}
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Auth: Prefer API Token; fallback to Global API Key + Email
	if c.config.APIToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIToken))
	} else if c.config.GlobalAPIKey != "" && c.config.Email != "" {
		req.Header.Set("X-Auth-Email", c.config.Email)
		req.Header.Set("X-Auth-Key", c.config.GlobalAPIKey)
	}
	req.Header.Set("Content-Type", "application/json")

	if c.debug {
		fmt.Fprintf(os.Stderr, "[DEBUG] Request Headers:\n")
		if c.config.APIToken != "" {
			fmt.Fprintf(os.Stderr, "  Authorization: Bearer %s...\n", c.config.APIToken[:min(10, len(c.config.APIToken))])
		} else if c.config.GlobalAPIKey != "" && c.config.Email != "" {
			fmt.Fprintf(os.Stderr, "  X-Auth-Email: %s\n", c.config.Email)
			fmt.Fprintf(os.Stderr, "  X-Auth-Key: %s...\n", c.config.GlobalAPIKey[:min(6, len(c.config.GlobalAPIKey))])
		}
		fmt.Fprintf(os.Stderr, "  Content-Type: application/json\n")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if c.debug {
		fmt.Fprintf(os.Stderr, "[DEBUG] Response Status: %d\n", resp.StatusCode)
		if len(respBody) > 0 && len(respBody) < 5000 {
			fmt.Fprintf(os.Stderr, "[DEBUG] Response Body: %s\n", string(respBody))
		} else if len(respBody) > 0 {
			fmt.Fprintf(os.Stderr, "[DEBUG] Response Body (truncated): %s...\n", string(respBody[:500]))
		}
	}

	var apiResp Response
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if c.verbose && len(apiResp.Messages) > 0 {
		fmt.Fprintf(os.Stderr, "[VERBOSE] API Messages:\n")
		for _, msg := range apiResp.Messages {
			fmt.Fprintf(os.Stderr, "  - %s (code: %d)\n", msg.Message, msg.Code)
		}
	}

	if !apiResp.Success {
		if len(apiResp.Errors) > 0 {
			// Use enhanced error parsing
			return nil, ParseAPIError(apiResp.Errors[0], endpoint, method)
		}
		return nil, fmt.Errorf("API request failed")
	}

	return &apiResp, nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetZone gets the zone information
func (c *Client) GetZone() (*Zone, error) {
	endpoint := fmt.Sprintf("zones/%s", c.config.ZoneID)
	resp, err := c.request("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var zone Zone
	if err := json.Unmarshal(resp.Result, &zone); err != nil {
		return nil, fmt.Errorf("failed to parse zone: %w", err)
	}

	return &zone, nil
}

// ListDNSRecords lists all DNS records for the zone
func (c *Client) ListDNSRecords() ([]DNSRecord, error) {
	endpoint := fmt.Sprintf("zones/%s/dns_records", c.config.ZoneID)
	resp, err := c.request("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var records []DNSRecord
	if err := json.Unmarshal(resp.Result, &records); err != nil {
		return nil, fmt.Errorf("failed to parse DNS records: %w", err)
	}

	return records, nil
}

// CreateDNSRecord creates a new DNS record
func (c *Client) CreateDNSRecord(record DNSRecord) (*DNSRecord, error) {
	endpoint := fmt.Sprintf("zones/%s/dns_records", c.config.ZoneID)
	resp, err := c.request("POST", endpoint, record)
	if err != nil {
		return nil, err
	}

	var createdRecord DNSRecord
	if err := json.Unmarshal(resp.Result, &createdRecord); err != nil {
		return nil, fmt.Errorf("failed to parse created record: %w", err)
	}

	return &createdRecord, nil
}

// UpdateDNSRecord updates an existing DNS record
func (c *Client) UpdateDNSRecord(recordID string, record DNSRecord) (*DNSRecord, error) {
	endpoint := fmt.Sprintf("zones/%s/dns_records/%s", c.config.ZoneID, recordID)
	resp, err := c.request("PATCH", endpoint, record)
	if err != nil {
		return nil, err
	}

	var updatedRecord DNSRecord
	if err := json.Unmarshal(resp.Result, &updatedRecord); err != nil {
		return nil, fmt.Errorf("failed to parse updated record: %w", err)
	}

	return &updatedRecord, nil
}

// DeleteDNSRecord deletes a DNS record
func (c *Client) DeleteDNSRecord(recordID string) error {
	endpoint := fmt.Sprintf("zones/%s/dns_records/%s", c.config.ZoneID, recordID)
	_, err := c.request("DELETE", endpoint, nil)
	return err
}

// FindDNSRecord finds a DNS record by name
func (c *Client) FindDNSRecord(name string) (*DNSRecord, error) {
	records, err := c.ListDNSRecords()
	if err != nil {
		return nil, err
	}

	for _, record := range records {
		if record.Name == name || record.Name == fmt.Sprintf("%s.%s", name, c.config.Zone) {
			return &record, nil
		}
	}

	return nil, fmt.Errorf("record not found: %s", name)
}

// ListWorkers lists all workers for the account
func (c *Client) ListWorkers() ([]Worker, error) {
	endpoint := fmt.Sprintf("accounts/%s/workers/scripts", c.config.AccountID)
	resp, err := c.request("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var workers []Worker
	if err := json.Unmarshal(resp.Result, &workers); err != nil {
		return nil, fmt.Errorf("failed to parse workers: %w", err)
	}

	return workers, nil
}

// GetPublicIP gets the current public IP address
func GetPublicIP() (string, error) {
	resp, err := http.Get("https://ipv4.icanhazip.com")
	if err != nil {
		// Try fallback services
		resp, err = http.Get("https://api.ipify.org")
		if err != nil {
			return "", fmt.Errorf("failed to get public IP: %w", err)
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read IP response: %w", err)
	}

	return string(bytes.TrimSpace(body)), nil
}

// DirectRequest makes a direct API request with custom method and endpoint
func (c *Client) DirectRequest(method, endpoint string, body interface{}) (json.RawMessage, error) {
	resp, err := c.request(method, endpoint, body)
	if err != nil {
		return nil, err
	}
	return resp.Result, nil
}
