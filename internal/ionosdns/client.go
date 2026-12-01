// Package ionosdns is a minimal client for the IONOS Hosting DNS API
// (https://developer.hosting.ionos.com/docs/dns), limited to the endpoints used by the provider.
package ionosdns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// DefaultURL is the base URL of the IONOS DNS API.
const DefaultURL = "https://api.hosting.ionos.com/dns"

// Record is a record to create or normalize.
type Record struct {
	Name     *string `json:"name,omitempty"`
	Type     *string `json:"type,omitempty"`
	Content  *string `json:"content,omitempty"`
	Ttl      *int32  `json:"ttl,omitempty"`
	Prio     *int32  `json:"prio,omitempty"`
	Disabled *bool   `json:"disabled,omitempty"`
}

// RecordResponse is a record returned by the API.
type RecordResponse struct {
	Id         *string `json:"id,omitempty"`
	Name       *string `json:"name,omitempty"`
	RootName   *string `json:"rootName,omitempty"`
	Type       *string `json:"type,omitempty"`
	Content    *string `json:"content,omitempty"`
	ChangeDate *string `json:"changeDate,omitempty"`
	Ttl        *int32  `json:"ttl,omitempty"`
	Prio       *int32  `json:"prio,omitempty"`
	Disabled   *bool   `json:"disabled,omitempty"`
}

// RecordUpdate is the body of a record update: only the set fields are sent.
type RecordUpdate struct {
	Disabled *bool   `json:"disabled,omitempty"`
	Content  *string `json:"content,omitempty"`
	Ttl      *int32  `json:"ttl,omitempty"`
	Prio     *int32  `json:"prio,omitempty"`
}

// Zone is a zone of the customer.
type Zone struct {
	Name *string `json:"name,omitempty"`
	Id   *string `json:"id,omitempty"`
	Type *string `json:"type,omitempty"`
}

// APIError is returned when the API answers with an error status.
type APIError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *APIError) Error() string {
	return e.Status
}

// Config configures a Client.
type Config struct {
	// URL is the base URL of the API, DefaultURL when empty.
	URL string
	// AuthHeader is the name of the header holding the API key (X-API-Key).
	AuthHeader string
	APIKey     string
	UserAgent  string
	// Debug logs the HTTP requests and responses (may contain secrets).
	Debug      bool
	HTTPClient *http.Client
}

// Client calls the IONOS DNS API.
type Client struct {
	cfg Config
}

// NewClient creates a client.
func NewClient(cfg Config) *Client {
	if cfg.URL == "" {
		cfg.URL = DefaultURL
	}
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 2 * time.Minute}
	}
	return &Client{cfg: cfg}
}

// GetZones lists the zones of the customer.
func (c *Client) GetZones(ctx context.Context) ([]Zone, error) {
	var zones []Zone
	err := c.do(ctx, http.MethodGet, "/v1/zones", nil, &zones)
	return zones, err
}

// CreateRecords creates records in a zone, and returns the created records.
func (c *Client) CreateRecords(ctx context.Context, zoneId string, records []Record) ([]RecordResponse, error) {
	var created []RecordResponse
	err := c.do(ctx, http.MethodPost, "/v1/zones/"+url.PathEscape(zoneId)+"/records", records, &created)
	return created, err
}

// GetRecord reads a record of a zone.
func (c *Client) GetRecord(ctx context.Context, zoneId, recordId string) (*RecordResponse, error) {
	var record RecordResponse
	err := c.do(ctx, http.MethodGet, recordPath(zoneId, recordId), nil, &record)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdateRecord updates a record of a zone, and returns the updated record.
func (c *Client) UpdateRecord(ctx context.Context, zoneId, recordId string, update RecordUpdate) (*RecordResponse, error) {
	var record RecordResponse
	err := c.do(ctx, http.MethodPut, recordPath(zoneId, recordId), update, &record)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// DeleteRecord deletes a record of a zone.
func (c *Client) DeleteRecord(ctx context.Context, zoneId, recordId string) error {
	return c.do(ctx, http.MethodDelete, recordPath(zoneId, recordId), nil, nil)
}

// NormalizeRecord returns the record as the API would store it (e.g. lower-case name, quoted TXT content).
func (c *Client) NormalizeRecord(ctx context.Context, record Record) (*Record, error) {
	var normalized Record
	err := c.do(ctx, http.MethodPost, "/v1/records/normalizer", record, &normalized)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}

func recordPath(zoneId, recordId string) string {
	return "/v1/zones/" + url.PathEscape(zoneId) + "/records/" + url.PathEscape(recordId)
}

func (c *Client) do(ctx context.Context, method, path string, in, out interface{}) error {
	var body io.Reader
	if in != nil {
		payload, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.cfg.URL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	req.Header.Set(c.cfg.AuthHeader, c.cfg.APIKey)

	if c.cfg.Debug {
		if dump, err := httputil.DumpRequestOut(req, true); err == nil {
			log.Printf("\n%s\n", string(dump))
		}
	}

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if c.cfg.Debug {
		if dump, err := httputil.DumpResponse(resp, true); err == nil {
			log.Printf("\n%s\n", string(dump))
		}
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: respBody}
	}

	if out != nil && len(bytes.TrimSpace(respBody)) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decoding the response of %s %s: %w", method, path, err)
		}
	}
	return nil
}
