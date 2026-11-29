package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/useragent"
	querystring "github.com/google/go-querystring/query"
)

const defaultBaseURL = "https://api.noderings.com/v1"

const headerOrganizationID = "X-Organization-ID"

// Client the NodeRings API client.
type Client struct {
	token string
	orgID string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(token, orgID string) (*Client, error) {
	if token == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	return &Client{
		token:      token,
		orgID:      orgID,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// ListZones lists all zones.
// https://docs.noderings.com/docs/client-api/DnsZoneService_ListDnsZones
func (c *Client) ListZones(ctx context.Context, pager *Pager) (*ZonesResponse, error) {
	endpoint := c.BaseURL.JoinPath("dns", "zones")

	values, err := querystring.Values(pager)
	if err != nil {
		return nil, err
	}

	endpoint.RawQuery = values.Encode()

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	result := new(ZonesResponse)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ListRecords lists all records.
// https://docs.noderings.com/docs/client-api/DnsRecordService_ListDnsRecords
func (c *Client) ListRecords(ctx context.Context, zoneID string, filter *RecordFilter, pager *Pager) (*RecordsResponse, error) {
	endpoint := c.BaseURL.JoinPath("dns", "zones", zoneID, "records")

	values, err := querystring.Values(filter)
	if err != nil {
		return nil, err
	}

	pValues, err := querystring.Values(pager)
	if err != nil {
		return nil, err
	}

	maps.Copy(values, pValues)

	endpoint.RawQuery = values.Encode()

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	result := new(RecordsResponse)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// UpsertRecord upserts a record.
// https://docs.noderings.com/docs/client-api/DnsRecordService_UpsertDnsRecord
func (c *Client) UpsertRecord(ctx context.Context, zoneID string, record Record) (*Record, error) {
	endpoint := c.BaseURL.JoinPath("dns", "zones", zoneID, "records")

	req, err := newJSONRequest(ctx, http.MethodPut, endpoint, UpsertRecordRequest{Record: record})
	if err != nil {
		return nil, err
	}

	result := new(Record)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DeleteRecord deletes a record.
// https://docs.noderings.com/docs/client-api/DnsRecordService_DeleteDnsRecord
func (c *Client) DeleteRecord(ctx context.Context, zoneID string, filter *RecordFilter) error {
	endpoint := c.BaseURL.JoinPath("dns", "zones", zoneID, "records")

	values, err := querystring.Values(filter)
	if err != nil {
		return err
	}

	endpoint.RawQuery = values.Encode()

	req, err := newJSONRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	return c.do(req, nil)
}

func (c *Client) do(req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	req.Header.Set("Authorization", "Bearer "+c.token)

	if c.orgID != "" {
		req.Header.Set(headerOrganizationID, c.orgID)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode/100 != 2 {
		return parseError(req, resp)
	}

	if result == nil {
		return nil
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	err = json.Unmarshal(raw, result)
	if err != nil {
		return errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	return nil
}

func newJSONRequest(ctx context.Context, method string, endpoint *url.URL, payload any) (*http.Request, error) {
	buf := new(bytes.Buffer)

	if payload != nil {
		err := json.NewEncoder(buf).Encode(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to create request JSON body: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), buf)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func parseError(req *http.Request, resp *http.Response) error {
	raw, _ := io.ReadAll(resp.Body)

	errAPI := new(APIError)

	err := json.Unmarshal(raw, errAPI)
	if err != nil {
		return errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	return errAPI
}
