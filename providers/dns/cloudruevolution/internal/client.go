package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/useragent"
)

const defaultBaseURL = "https://dns.api.cloud.ru"

// Client the Cloud.ru Evolution DNS API client.
type Client struct {
	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(hc *http.Client) *Client {
	baseURL, _ := url.Parse(defaultBaseURL)

	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}

	return &Client{
		BaseURL:    baseURL,
		HTTPClient: hc,
	}
}

// GetPublicZones lists all the public zones of a project.
// https://cloud.ru/docs/evolution-dns/ug/topics/api-ref__evolution-dns#tag/PublicZoneService/operation/PublicZoneService_List
func (c *Client) GetPublicZones(ctx context.Context, projectID, pageToken string) (*PublicZonesResponse, error) {
	endpoint := c.BaseURL.JoinPath("v1", "publicZones")

	query := endpoint.Query()
	query.Set("projectId", projectID)

	if pageToken != "" {
		query.Set("pageToken", pageToken)
	}

	endpoint.RawQuery = query.Encode()

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	result := new(PublicZonesResponse)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// CreatePublicRecord creates a record in a public zone.
// https://cloud.ru/docs/evolution-dns/ug/topics/api-ref__evolution-dns#tag/PublicRecordSoleService/operation/PublicRecordSoleService_Create
func (c *Client) CreatePublicRecord(ctx context.Context, record PublicRecord) (*Operation, error) {
	endpoint := c.BaseURL.JoinPath("v1", "publicRecordsSole")

	req, err := newJSONRequest(ctx, http.MethodPost, endpoint, record)
	if err != nil {
		return nil, err
	}

	result := new(Operation)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DeletePublicRecord deletes a record of a public zone.
// https://cloud.ru/docs/evolution-dns/ug/topics/api-ref__evolution-dns#tag/PublicRecordSoleService/operation/PublicRecordSoleService_Delete
func (c *Client) DeletePublicRecord(ctx context.Context, recordID string) (*Operation, error) {
	endpoint := c.BaseURL.JoinPath("v1", "publicRecordsSole", recordID)

	req, err := newJSONRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return nil, err
	}

	result := new(Operation)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetOperation gets an operation.
// https://cloud.ru/docs/evolution-dns/ug/topics/api-ref__evolution-dns#tag/OperationService/operation/OperationService_Get
func (c *Client) GetOperation(ctx context.Context, operationID string) (*Operation, error) {
	endpoint := c.BaseURL.JoinPath("v1", "operations", operationID)

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	result := new(Operation)

	err = c.do(req, result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (c *Client) do(req *http.Request, result any) error {
	return do(c.HTTPClient, req, result)
}

func do(hc *http.Client, req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	resp, err := hc.Do(req)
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

	println(string(raw))

	apiErr := new(APIError)

	err := json.Unmarshal(raw, apiErr)
	if err != nil || apiErr.Message == "" {
		return errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	return apiErr
}
