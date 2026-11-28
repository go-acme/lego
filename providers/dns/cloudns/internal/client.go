package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	querystring "github.com/google/go-querystring/query"
)

const defaultBaseURL = "https://api.cloudns.net/dns/"

// Client the ClouDNS client.
type Client struct {
	authID       string
	subAuthID    string
	authPassword string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a ClouDNS client.
func NewClient(authID, subAuthID, authPassword string) (*Client, error) {
	if authID == "" && subAuthID == "" {
		return nil, errors.New("credentials missing: authID or subAuthID")
	}

	if authPassword == "" {
		return nil, errors.New("credentials missing: authPassword")
	}

	baseURL, err := url.Parse(defaultBaseURL)
	if err != nil {
		return nil, err
	}

	return &Client{
		authID:       authID,
		subAuthID:    subAuthID,
		authPassword: authPassword,
		BaseURL:      baseURL,
		HTTPClient:   &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// GetZone gets domain name information.
// https://www.cloudns.net/wiki/article/134/
func (c *Client) GetZone(ctx context.Context, zoneName string) (*Zone, error) {
	endpoint := c.BaseURL.JoinPath("get-zone-info.json")

	q := endpoint.Query()
	q.Set("domain-name", zoneName)
	endpoint.RawQuery = q.Encode()

	req, err := c.newRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	rawResult, err := c.do(req)
	if err != nil {
		return nil, err
	}

	zone := new(Zone)

	if len(rawResult) > 0 {
		if err = json.Unmarshal(rawResult, zone); err != nil {
			return nil, errutils.NewUnmarshalError(req, http.StatusOK, rawResult, err)
		}
	}

	return zone, nil
}

// ListRecords lists records.
// https://www.cloudns.net/wiki/article/57/
func (c *Client) ListRecords(ctx context.Context, filter RecordsFilter) (map[string]Record, error) {
	endpoint := c.BaseURL.JoinPath("records.json")

	values, err := querystring.Values(filter)
	if err != nil {
		return nil, err
	}

	endpoint.RawQuery = values.Encode()

	req, err := c.newRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	rawResult, err := c.do(req)
	if err != nil {
		return nil, err
	}

	// the API returns [] when there is no records.
	if string(rawResult) == "[]" {
		return nil, nil
	}

	var raw map[string]Record
	if err = json.Unmarshal(rawResult, &raw); err != nil {
		return nil, errutils.NewUnmarshalError(req, http.StatusOK, rawResult, err)
	}

	return raw, nil
}

// AddRecord adds a record.
// https://www.cloudns.net/wiki/article/58/
func (c *Client) AddRecord(ctx context.Context, rr RecordRequest) error {
	endpoint := c.BaseURL.JoinPath("add-record.json")

	rr.TTL = ttlRounder(rr.TTL)

	values, err := querystring.Values(rr)
	if err != nil {
		return err
	}

	endpoint.RawQuery = values.Encode()

	req, err := c.newRequest(ctx, http.MethodPost, endpoint)
	if err != nil {
		return err
	}

	rawResult, err := c.do(req)
	if err != nil {
		return err
	}

	result := apiResponse{}

	if err = json.Unmarshal(rawResult, &result); err != nil {
		return errutils.NewUnmarshalError(req, http.StatusOK, rawResult, err)
	}

	if result.Status != "Success" {
		return fmt.Errorf("%s: %s", result.Status, result.StatusDescription)
	}

	return nil
}

// RemoveRecord removes a record.
// https://www.cloudns.net/wiki/article/59/
func (c *Client) RemoveRecord(ctx context.Context, recordID int, zoneName string) error {
	endpoint := c.BaseURL.JoinPath("delete-record.json")

	q := endpoint.Query()
	q.Set("domain-name", zoneName)
	q.Set("record-id", strconv.Itoa(recordID))
	endpoint.RawQuery = q.Encode()

	req, err := c.newRequest(ctx, http.MethodPost, endpoint)
	if err != nil {
		return err
	}

	rawResult, err := c.do(req)
	if err != nil {
		return err
	}

	result := apiResponse{}
	if err = json.Unmarshal(rawResult, &result); err != nil {
		return errutils.NewUnmarshalError(req, http.StatusOK, rawResult, err)
	}

	if result.Status != "Success" {
		return fmt.Errorf("%s: %s", result.Status, result.StatusDescription)
	}

	return nil
}

// GetSyncProgress gets sync progress of all CloudDNS NS servers.
func (c *Client) GetSyncProgress(ctx context.Context, zoneName string) (*SyncProgress, error) {
	statuses, err := c.listUpdateStatus(ctx, zoneName)
	if err != nil {
		return nil, err
	}

	updatedCount := 0

	for _, status := range statuses {
		if status.Updated {
			updatedCount++
		}
	}

	return &SyncProgress{Complete: updatedCount == len(statuses), Updated: updatedCount, Total: len(statuses)}, nil
}

// listUpdateStatus lists update status.
// https://www.cloudns.net/wiki/article/53/
func (c *Client) listUpdateStatus(ctx context.Context, zoneName string) ([]UpdateStatus, error) {
	endpoint := c.BaseURL.JoinPath("update-status.json")

	q := endpoint.Query()
	q.Set("domain-name", zoneName)
	endpoint.RawQuery = q.Encode()

	req, err := c.newRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	rawResult, err := c.do(req)
	if err != nil {
		return nil, err
	}

	// the API returns [] when there is no status.
	if string(rawResult) == "[]" {
		return nil, errors.New("no nameservers status returned")
	}

	var statuses []UpdateStatus
	if err = json.Unmarshal(rawResult, &statuses); err != nil {
		return nil, errutils.NewUnmarshalError(req, http.StatusOK, rawResult, err)
	}

	return statuses, nil
}

func (c *Client) newRequest(ctx context.Context, method string, endpoint *url.URL) (*http.Request, error) {
	q := endpoint.Query()

	if c.subAuthID != "" {
		q.Set("sub-auth-id", c.subAuthID)
	} else {
		q.Set("auth-id", c.authID)
	}

	q.Set("auth-password", c.authPassword)

	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	return req, nil
}

func (c *Client) do(req *http.Request) (json.RawMessage, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, errutils.NewUnexpectedResponseStatusCodeError(req, resp)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	return raw, nil
}

// ttlRounder rounds the given TTL in seconds to the next accepted value.
// Accepted TTL values are:
//   - 60 = 1 minute
//   - 300 = 5 minutes
//   - 900 = 15 minutes
//   - 1800 = 30 minutes
//   - 3600 = 1 hour
//   - 21600 = 6 hours
//   - 43200 = 12 hours
//   - 86400 = 1 day
//   - 172800 = 2 days
//   - 259200 = 3 days
//   - 604800 = 1 week
//   - 1209600 = 2 weeks
//   - 2592000 = 1 month
//
// See https://www.cloudns.net/wiki/article/58/ for details.
func ttlRounder(ttl int) int {
	for _, validTTL := range []int{60, 300, 900, 1800, 3600, 21600, 43200, 86400, 172800, 259200, 604800, 1209600} {
		if ttl <= validTTL {
			return validTTL
		}
	}

	return 2592000
}
