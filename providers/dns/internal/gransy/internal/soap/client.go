package soap

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/useragent"
)

const DefaultBaseURL = "https://subreg.cz/soap/cmd.php"

// Client the Gransy (subreg.cz) SOAP API client.
type Client struct {
	login    string
	password string

	typesNS          string
	soapActionPrefix string

	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(baseURL, login, password string) (*Client, error) {
	if login == "" || password == "" {
		return nil, errors.New("credentials missing")
	}

	bu, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	query := bu.Query()
	query.Set("soap_format", "1")
	bu.RawQuery = query.Encode()

	return &Client{
		login:            login,
		password:         password,
		typesNS:          "http://" + bu.Host + "/types",
		soapActionPrefix: "http://" + bu.Host + "/wsdl#",
		BaseURL:          bu,
		HTTPClient:       &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// ListDomains lists the domains of the account.
// https://subreg.cz/manual/?cmd=Domains_List
func (c *Client) ListDomains(ctx context.Context) ([]Domain, error) {
	ssid := getSSID(ctx)

	data, err := call[DomainsListData](ctx, c, "Domains_List", DomainsList{NS: c.typesNS, SSID: ssid})
	if err != nil {
		return nil, err
	}

	if data == nil {
		return nil, nil
	}

	return data.Domains, nil
}

// GetDNSZone gets the DNS records of a domain.
// https://subreg.cz/manual/?cmd=Get_DNS_Zone
func (c *Client) GetDNSZone(ctx context.Context, domain string) ([]Record, error) {
	ssid := getSSID(ctx)

	data, err := call[GetDNSZoneData](ctx, c, "Get_DNS_Zone", GetDNSZone{NS: c.typesNS, SSID: ssid, Domain: domain})
	if err != nil {
		return nil, err
	}

	if data == nil {
		return nil, nil
	}

	return data.Records, nil
}

// AddDNSRecord adds a DNS record to a domain and returns the ID of the new record.
// https://subreg.cz/manual/?cmd=Add_DNS_Record
func (c *Client) AddDNSRecord(ctx context.Context, domain string, record Record) (string, error) {
	ssid := getSSID(ctx)

	cmd := AddDNSRecord{NS: c.typesNS, SSID: ssid, Domain: domain, Record: record}

	data, err := call[AddDNSRecordData](ctx, c, "Add_DNS_Record", cmd)
	if err != nil {
		return "", err
	}

	if data == nil || data.RecordID == "" {
		return "", errors.New("no record ID provided by the server")
	}

	return data.RecordID, nil
}

// ModifyDNSRecord modifies a DNS record of a domain.
// https://subreg.cz/manual/?cmd=Modify_DNS_Record
func (c *Client) ModifyDNSRecord(ctx context.Context, domain string, record Record) error {
	ssid := getSSID(ctx)

	cmd := ModifyDNSRecord{NS: c.typesNS, SSID: ssid, Domain: domain, Record: record}

	_, err := call[Empty](ctx, c, "Modify_DNS_Record", cmd)

	return err
}

// DeleteDNSRecord deletes a DNS record of a domain.
// https://subreg.cz/manual/?cmd=Delete_DNS_Record
func (c *Client) DeleteDNSRecord(ctx context.Context, domain, recordID string) error {
	ssid := getSSID(ctx)

	cmd := DeleteDNSRecord{NS: c.typesNS, SSID: ssid, Domain: domain, Record: RecordReference{ID: recordID}}

	_, err := call[Empty](ctx, c, "Delete_DNS_Record", cmd)

	return err
}

func call[T any](ctx context.Context, c *Client, command string, cmd any) (*T, error) {
	req, err := newRequest(ctx, c.BaseURL, c.soapActionPrefix, command, cmd)
	if err != nil {
		return nil, err
	}

	return do[T](c.HTTPClient, req)
}

func do[T any](client *http.Client, req *http.Request) (*T, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, errutils.NewHTTPDoError(req, err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errutils.NewReadResponseError(req, resp.StatusCode, err)
	}

	var envlp ResponseEnvelope[T]

	err = xml.Unmarshal(raw, &envlp)
	if err != nil {
		if resp.StatusCode/100 != 2 {
			return nil, errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
		}

		return nil, errutils.NewUnmarshalError(req, resp.StatusCode, raw, err)
	}

	if envlp.Body.Fault != nil {
		return nil, envlp.Body.Fault
	}

	if resp.StatusCode/100 != 2 {
		return nil, errutils.NewUnexpectedStatusCodeError(req, resp.StatusCode, raw)
	}

	if envlp.Body.Container == nil {
		return nil, errutils.NewUnmarshalError(req, resp.StatusCode, raw, errors.New("missing response"))
	}

	response := envlp.Body.Container.Response

	switch response.Status {
	case statusOK:
		return response.Data, nil

	case statusError:
		if response.Error == nil {
			return nil, errors.New("unknown error")
		}

		return nil, response.Error

	default:
		return nil, fmt.Errorf("invalid status: %q", response.Status)
	}
}

func newRequest(ctx context.Context, endpoint *url.URL, soapActionPrefix, command string, cmd any) (*http.Request, error) {
	buf := new(bytes.Buffer)

	buf.WriteString(xml.Header)

	encoder := xml.NewEncoder(buf)

	defer func() { _ = encoder.Close() }()

	err := encoder.Encode(newEnvelope(cmd))
	if err != nil {
		return nil, fmt.Errorf("failed to create request XML body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), buf)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	useragent.SetHeader(req.Header)

	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("Accept", "text/xml")
	req.Header.Set("SOAPAction", `"`+soapActionPrefix+command+`"`)

	return req, nil
}
