package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/useragent"
	querystring "github.com/google/go-querystring/query"
)

const defaultBaseURL = "https://api.nanelo.com/v1/header"

// APIKeyHeader API key header.
const APIKeyHeader = "X-Api-Key"

// Client the Nanelo API client.
type Client struct {
	apiKey string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	return &Client{
		apiKey:     apiKey,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (c *Client) ListZones(ctx context.Context) ([]string, error) {
	endpoint := c.BaseURL.JoinPath("dns", "getzones")

	req, err := newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result ZonesEnvelope

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	return result.Zones, nil
}

func (c *Client) ListRecords(ctx context.Context, domain string) ([]Record, error) {
	endpoint := c.BaseURL.JoinPath("dns", "getrecords")

	values := url.Values{}
	values.Set("domain", domain)

	req, err := newRequest(ctx, http.MethodGet, endpoint, values)
	if err != nil {
		return nil, err
	}

	var result RecordsEnvelope

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	return result.Records, nil
}

func (c *Client) AddRecord(ctx context.Context, domain string, record Record) error {
	endpoint := c.BaseURL.JoinPath("dns", "addrecord")

	values, err := querystring.Values(record)
	if err != nil {
		return err
	}

	values.Set("domain", domain)

	req, err := newRequest(ctx, http.MethodPost, endpoint, values)
	if err != nil {
		return err
	}

	return c.do(req, nil)
}

func (c *Client) DeleteRecord(ctx context.Context, domain string, record Record) error {
	endpoint := c.BaseURL.JoinPath("dns", "deleterecord")

	values, err := querystring.Values(record)
	if err != nil {
		return err
	}

	values.Set("domain", domain)

	req, err := newRequest(ctx, http.MethodPost, endpoint, values)
	if err != nil {
		return err
	}

	return c.do(req, nil)
}

func (c *Client) do(req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	req.Header.Set(APIKeyHeader, c.apiKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode/100 != 2 {
		return parseError(req, resp)
	}

	var envelope APIEnvelope

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	err = json.Unmarshal(raw, &envelope)
	if err != nil {
		return errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	if !envelope.OK {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    envelope.ErrorMsg,
		}
	}

	if result == nil {
		return nil
	}

	err = json.Unmarshal(envelope.Result, result)
	if err != nil {
		return errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	return nil
}

func newRequest(ctx context.Context, method string, endpoint *url.URL, values url.Values) (*http.Request, error) {
	var body io.Reader
	if method == http.MethodPost {
		body = bytes.NewReader([]byte(values.Encode()))
	} else {
		endpoint.RawQuery = values.Encode()

		body = http.NoBody
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	return req, nil
}

func parseError(req *http.Request, resp *http.Response) error {
	raw, _ := io.ReadAll(resp.Body)

	var envelope APIEnvelope

	err := json.Unmarshal(raw, &envelope)
	if err != nil {
		return errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    envelope.ErrorMsg,
	}
}

// TTLRounder rounds the given TTL in seconds to the next accepted value.
func TTLRounder(ttl int) int {
	for _, validTTL := range []int{60, 300, 900, 1800, 3600, 7200, 18000, 43200, 86400} {
		if ttl <= validTTL {
			return validTTL
		}
	}

	return 3600
}
