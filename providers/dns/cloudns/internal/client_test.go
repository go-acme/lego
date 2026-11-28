package internal

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupClient(subAuthID string) func(server *httptest.Server) (*Client, error) {
	return func(server *httptest.Server) (*Client, error) {
		client, err := NewClient("myAuthID", subAuthID, "myAuthPassword")
		if err != nil {
			return nil, err
		}

		client.BaseURL, _ = url.Parse(server.URL)
		client.HTTPClient = server.Client()

		return client, nil
	}
}

func TestNewClient(t *testing.T) {
	testCases := []struct {
		desc         string
		authID       string
		subAuthID    string
		authPassword string
		expected     string
	}{
		{
			desc:         "all provided",
			authID:       "1000",
			subAuthID:    "1111",
			authPassword: "no-secret",
		},
		{
			desc:         "missing authID & subAuthID",
			authID:       "",
			subAuthID:    "",
			authPassword: "no-secret",
			expected:     "credentials missing: authID or subAuthID",
		},
		{
			desc:         "missing authID & subAuthID",
			authID:       "",
			subAuthID:    "present",
			authPassword: "",
			expected:     "credentials missing: authPassword",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client, err := NewClient(test.authID, test.subAuthID, test.authPassword)

			if test.expected != "" {
				assert.Nil(t, client)
				require.EqualError(t, err, test.expected)
			} else {
				assert.NotNil(t, client)
				require.NoError(t, err)
			}
		})
	}
}

func TestClient_AddRecord(t *testing.T) {
	type expected struct {
		query    url.Values
		errorMsg string
	}

	testCases := []struct {
		desc        string
		authID      string
		subAuthID   string
		zoneName    string
		host        string
		value       string
		ttl         int
		apiResponse string
		expected    expected
	}{
		{
			desc:        "sub-zone",
			authID:      "myAuthID",
			zoneName:    "example.com",
			host:        "_acme-challenge.foo",
			value:       "txtTXTtxtTXTtxtTXTtxtTXT",
			ttl:         60,
			apiResponse: `{"status":"Success","statusDescription":"The record was added successfully."}`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"host":          {"_acme-challenge.foo"},
					"record":        {"txtTXTtxtTXTtxtTXTtxtTXT"},
					"record-type":   {"TXT"},
					"ttl":           {"60"},
				},
			},
		},
		{
			desc:        "main zone (authID)",
			authID:      "myAuthID",
			zoneName:    "example.com",
			host:        "_acme-challenge",
			value:       "TXTtxtTXTtxtTXTtxtTXTtxt",
			ttl:         60,
			apiResponse: `{"status":"Success","statusDescription":"The record was added successfully."}`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"host":          {"_acme-challenge"},
					"record":        {"TXTtxtTXTtxtTXTtxtTXTtxt"},
					"record-type":   {"TXT"},
					"ttl":           {"60"},
				},
			},
		},
		{
			desc:        "main zone (subAuthID)",
			subAuthID:   "mySubAuthID",
			zoneName:    "example.com",
			host:        "_acme-challenge",
			value:       "TXTtxtTXTtxtTXTtxtTXTtxt",
			ttl:         60,
			apiResponse: `{"status":"Success","statusDescription":"The record was added successfully."}`,
			expected: expected{
				query: url.Values{
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"host":          {"_acme-challenge"},
					"record":        {"TXTtxtTXTtxtTXTtxtTXTtxt"},
					"record-type":   {"TXT"},
					"sub-auth-id":   {"mySubAuthID"},
					"ttl":           {"60"},
				},
			},
		},
		{
			desc:        "invalid status",
			authID:      "myAuthID",
			zoneName:    "example.com",
			host:        "_acme-challenge",
			value:       "TXTtxtTXTtxtTXTtxtTXTtxt",
			ttl:         120,
			apiResponse: `{"status":"Failed","statusDescription":"Invalid TTL. Choose from the list of the values we support."}`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"host":          {"_acme-challenge"},
					"record":        {"TXTtxtTXTtxtTXTtxtTXTtxt"},
					"record-type":   {"TXT"},
					"ttl":           {"300"},
				},
				errorMsg: "failed to add TXT record: Failed Invalid TTL. Choose from the list of the values we support.",
			},
		},
		{
			desc:        "invalid json response",
			authID:      "myAuthID",
			zoneName:    "example.com",
			host:        "_acme-challenge",
			value:       "TXTtxtTXTtxtTXTtxtTXTtxt",
			ttl:         300,
			apiResponse: `[{}]`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"host":          {"_acme-challenge"},
					"record":        {"TXTtxtTXTtxtTXTtxtTXTtxt"},
					"record-type":   {"TXT"},
					"ttl":           {"300"},
				},
				errorMsg: "unable to unmarshal response: [status code: 200] body: [{}] error: json: cannot unmarshal array into Go value of type internal.apiResponse",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := servermock.NewBuilder[*Client](setupClient(test.subAuthID)).
				Route("POST /add-record.json",
					servermock.RawStringResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						WithValues(test.expected.query),
				).
				Build(t)

			rr := RecordRequest{
				DomainName: test.zoneName,
				Host:       test.host,
				Value:      test.value,
				TTL:        test.ttl,
				Type:       "TXT",
			}

			err := client.AddRecord(t.Context(), rr)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestClient_RemoveRecord(t *testing.T) {
	type expected struct {
		query    url.Values
		errorMsg string
	}

	testCases := []struct {
		desc        string
		id          int
		zoneName    string
		apiResponse string
		expected    expected
	}{
		{
			desc:        "record found",
			id:          5769228,
			zoneName:    "foo.com",
			apiResponse: `{ "status": "Success", "statusDescription": "The record was deleted successfully." }`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"foo.com"},
					"record-id":     {"5769228"},
				},
			},
		},
		{
			desc:        "record not found",
			id:          5769000,
			zoneName:    "foo.com",
			apiResponse: `{ "status": "Failed", "statusDescription": "Invalid record-id param." }`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"foo.com"},
					"record-id":     {"5769000"},
				},
				errorMsg: "failed to remove TXT record: Failed Invalid record-id param.",
			},
		},
		{
			desc:        "invalid json response",
			id:          44,
			zoneName:    "foo-plus.com",
			apiResponse: `[{}]`,
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"foo-plus.com"},
					"record-id":     {"44"},
				},
				errorMsg: "unable to unmarshal response: [status code: 200] body: [{}] error: json: cannot unmarshal array into Go value of type internal.apiResponse",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := servermock.NewBuilder[*Client](setupClient("")).
				Route("POST /delete-record.json",
					servermock.RawStringResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						WithValues(test.expected.query),
				).
				Build(t)

			err := client.RemoveRecord(t.Context(), test.id, test.zoneName)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
