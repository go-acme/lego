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
)

const defaultBaseURL = "https://www.nonamedomain.hu/api"

// Client the Noname Domain API client.
type Client struct {
	username string
	password string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(username, password string) (*Client, error) {
	if username == "" || password == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	return &Client{
		username:   username,
		password:   password,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// GetRecords returns all the records of a domain.
func (c *Client) GetRecords(ctx context.Context, domain string) ([]Record, error) {
	endpoint := c.BaseURL.JoinPath("tapi", "domain", domain)

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result APIResponse[RecordsResult]

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	return result.Result.Records, nil
}

// CreateRecord creates a record, and returns its hash.
func (c *Client) CreateRecord(ctx context.Context, domain string, record Record) (string, error) {
	endpoint := c.BaseURL.JoinPath("tapi", "domain", domain)

	req, err := newJSONRequest(ctx, http.MethodPut, endpoint, record)
	if err != nil {
		return "", err
	}

	var result APIResponse[CreateRecordResult]

	err = c.do(req, &result)
	if err != nil {
		return "", err
	}

	if len(result.Result.Hash) == 0 {
		return "", errors.New("missing record hash in the response")
	}

	return result.Result.Hash[0], nil
}

// DeleteRecord deletes a record.
func (c *Client) DeleteRecord(ctx context.Context, domain, hash string) error {
	endpoint := c.BaseURL.JoinPath("tapi", "domain", domain, hash)

	req, err := newJSONRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	var result APIResponse[DeleteRecordResult]

	err = c.do(req, &result)
	if err != nil {
		return err
	}

	if result.Result.Deleted == 0 {
		return fmt.Errorf("record %s not deleted", hash)
	}

	return nil
}

func (c *Client) do(req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	tok := getToken(req.Context())
	if tok != "" {
		req.Header.Set(tokenHeader, tok)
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

	var response APIResponse[ErrorResult]

	err := json.Unmarshal(raw, &response)
	if err != nil || response.Result.Error == nil {
		return errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	return fmt.Errorf("%d: %w", resp.StatusCode, response.Result.Error)
}
