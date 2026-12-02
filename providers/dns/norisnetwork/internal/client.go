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
	"strconv"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/useragent"
	querystring "github.com/google/go-querystring/query"
)

const defaultBaseURL = "https://service-api.noris.net/v1/api/"

const tokenHeader = "X-noris-API-Token"

// Client the Noris Network API client.
type Client struct {
	token string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	return &Client{
		token:      token,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// FindZone finds the zone related to the given FQDN.
// It returns nil when no zone is found.
// https://service-api.noris.net/v1/docs/#tag/DNS/operation/getDNSZones
func (c *Client) FindZone(ctx context.Context, fqdn string) (*Zone, error) {
	endpoint := c.BaseURL.JoinPath("data", "dns", "zone", "/")

	pq := &PagedQuery{}

	err := pq.SetQuery(ZoneQuery{ForFQDN: fqdn})
	if err != nil {
		return nil, err
	}

	values, err := querystring.Values(pq)
	if err != nil {
		return nil, err
	}

	endpoint.RawQuery = values.Encode()

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result APIResponse[[]Zone]

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, nil
	}

	return &result.Data[0], nil
}

// GetRecords gets the records of a zone.
// https://service-api.noris.net/v1/docs/#tag/DNS/operation/getDNSRecords
func (c *Client) GetRecords(ctx context.Context, zoneID int64) ([]Record, error) {
	endpoint := c.BaseURL.JoinPath("data", "dns", "record", "/")

	pq := &PagedQuery{}

	err := pq.SetQuery(RecordQuery{Zone: &ZoneQuery{ID: zoneID}})
	if err != nil {
		return nil, err
	}

	values, err := querystring.Values(pq)
	if err != nil {
		return nil, err
	}

	endpoint.RawQuery = values.Encode()

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result RecordsResponse

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	return result.Data, nil
}

// CreateRecord creates a record.
func (c *Client) CreateRecord(ctx context.Context, zoneID int64, record RecordCreate) error {
	payload := ZoneUpdate{
		Attributes: Attributes{
			LogMessage: "dns-01 challenge create",
			Create:     []RecordCreate{record},
			Delete:     []RecordDelete{},
		},
	}

	return c.updateZone(ctx, zoneID, payload)
}

// DeleteRecord deletes a record.
func (c *Client) DeleteRecord(ctx context.Context, zoneID, recordID int64) error {
	payload := ZoneUpdate{
		Attributes: Attributes{
			LogMessage: "dns-01 challenge delete",
			Create:     []RecordCreate{},
			Delete:     []RecordDelete{{ID: recordID}},
		},
	}

	return c.updateZone(ctx, zoneID, payload)
}

// https://service-api.noris.net/v1/docs/#tag/DNS/operation/patchDNSZoneByID
func (c *Client) updateZone(ctx context.Context, zoneID int64, update ZoneUpdate) error {
	endpoint := c.BaseURL.JoinPath("data", "dns", "zone", strconv.FormatInt(zoneID, 10), "/")

	req, err := newJSONRequest(ctx, http.MethodPatch, endpoint, update)
	if err != nil {
		return err
	}

	var result APIResponse[[]Zone]

	return c.do(req, &result)
}

func (c *Client) do(req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	req.Header.Set(tokenHeader, c.token)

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
