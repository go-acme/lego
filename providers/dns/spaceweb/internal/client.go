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

const defaultBaseURL = "https://api.sweb.ru"

const (
	ActionAdd    = "add"
	ActionDelete = "del"
)

// Client the SpaceWeb API client.
type Client struct {
	login      string
	password   string
	totpSecret string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(login, password, totpSecret string) (*Client, error) {
	if login == "" || password == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	return &Client{
		login:      login,
		password:   password,
		totpSecret: totpSecret,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// GetRecords gets the DNS records of a domain.
// https://apidoc.sweb.ru/domains/dns#info
func (c *Client) GetRecords(ctx context.Context, domain string) ([]Record, error) {
	endpoint := c.BaseURL.JoinPath("domains", "dns")

	payload := newAPIRequest("info", DomainParams{Domain: domain})

	var result []Record

	err := c.doRPC(ctx, endpoint, payload, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// EditTXT adds or removes a TXT record.
// https://apidoc.sweb.ru/domains/dns#editTxt
func (c *Client) EditTXT(ctx context.Context, params EditTxtParams) error {
	endpoint := c.BaseURL.JoinPath("domains", "dns")

	payload := newAPIRequest("editTxt", params)

	return c.doRPC(ctx, endpoint, payload, nil)
}

func (c *Client) doRPC(ctx context.Context, endpoint *url.URL, payload APIRequest, result any) error {
	req, err := newJSONRequest(ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return err
	}

	tok := getToken(ctx)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	return do(c.HTTPClient, req, result)
}

func do(client *http.Client, req *http.Request, result any) error {
	useragent.SetHeader(req.Header)

	resp, err := client.Do(req)
	if err != nil {
		return errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	if resp.StatusCode/100 != 2 {
		return parseError(req, resp.StatusCode, raw)
	}

	response := APIResponse[any]{Result: result}

	err = json.Unmarshal(raw, &response)
	if err != nil {
		return errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	if response.Error != nil {
		return response.Error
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

func parseError(req *http.Request, statusCode int, raw []byte) error {
	var response APIResponse[any]

	err := json.Unmarshal(raw, &response)
	if err != nil || response.Error == nil {
		return errutils.NewUnexpectedStatusCodeError(req, statusCode, raw)
	}

	return response.Error
}
