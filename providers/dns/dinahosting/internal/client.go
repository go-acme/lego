package internal

import (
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

const defaultBaseURL = "https://dinahosting.com/special/api.php"

// codeSuccess Command execution ended OK and returned data if any.
const codeSuccess = 1000

// Client the Dinahosting API client.
type Client struct {
	username string
	password string

	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(username, password string) (*Client, error) {
	if username == "" || password == "" {
		return nil, errors.New("credentials missing")
	}

	return &Client{
		username:   username,
		password:   password,
		BaseURL:    defaultBaseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (c *Client) AddTXTRecord(ctx context.Context, record TXTRecord) error {
	payload := url.Values{
		"domain":   {record.Domain},
		"hostname": {record.Hostname},
		"text":     {record.Value},
	}

	req, err := c.newRequest(ctx, "Domain_Zone_AddTypeTXT", payload)
	if err != nil {
		return err
	}

	return c.do(req)
}

func (c *Client) DeleteTXTRecord(ctx context.Context, record TXTRecord) error {
	payload := url.Values{
		"domain":   {record.Domain},
		"hostname": {record.Hostname},
		"value":    {record.Value},
	}

	req, err := c.newRequest(ctx, "Domain_Zone_DeleteTypeTXT", payload)
	if err != nil {
		return err
	}

	return c.do(req)
}

func (c *Client) do(req *http.Request) error {
	useragent.SetHeader(req.Header)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	if resp.StatusCode/100 != 2 {
		return errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	result := new(APIEnvelope)

	err = json.Unmarshal(raw, result)
	if err != nil {
		return errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	if result.ResponseCode != codeSuccess {
		return result.AsError()
	}

	return nil
}

func (c *Client) newRequest(ctx context.Context, command string, values url.Values) (*http.Request, error) {
	endpoint, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}

	values.Set("AUTH_USER", c.username)
	values.Set("AUTH_PWD", c.password)
	values.Set("responseType", "Json")
	values.Set("command", command)

	endpoint.RawQuery = values.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	return req, nil
}
