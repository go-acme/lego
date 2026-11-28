package internal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

func TestClient_GetZone(t *testing.T) {
	type expected struct {
		zone     *Zone
		errorMsg string
	}

	testCases := []struct {
		desc        string
		zoneName    string
		apiResponse string
		expected    expected
	}{
		{
			desc:        "success",
			zoneName:    "example.com",
			apiResponse: "get-zone-info.json",
			expected: expected{
				zone: &Zone{
					Name: "example.com",
					Type: "master",
				},
			},
		},
		{
			desc:        "invalid json response",
			zoneName:    "example.com",
			apiResponse: `[{}]`,
			expected: expected{
				errorMsg: "unable to unmarshal response: [status code: 200] body: [{}] error: json: cannot unmarshal array into Go value of type internal.Zone",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := servermock.NewBuilder[*Client](setupClient("")).
				Route("GET /get-zone-info.json",
					mockServerResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						With("auth-id", "myAuthID").
						With("auth-password", "myAuthPassword").
						With("domain-name", "example.com"),
				).
				Build(t)

			zone, err := client.GetZone(t.Context(), test.zoneName)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.expected.zone, zone)
			}
		})
	}
}

func TestClient_ListRecord(t *testing.T) {
	type expected struct {
		txtRecords map[string]Record
		errorMsg   string
	}

	testCases := []struct {
		desc        string
		authFQDN    string
		zoneName    string
		apiResponse string
		expected    expected
	}{
		{
			desc:        "success",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: "records.json",
			expected: expected{
				txtRecords: map[string]Record{
					"181805209": {
						ID:     181805209,
						Type:   "TXT",
						Host:   "_github-challenge",
						Record: "b66b8324b5",
						TTL:    300,
						Status: 1,
					},
					"5769228": {
						ID:     5769228,
						Type:   "TXT",
						Host:   "_acme-challenge",
						Record: "txtTXTtxtTXTtxtTXTtxtTXT",
						TTL:    3600,
						Status: 1,
					},
				},
			},
		},
		{
			desc:        "zero records",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: `[]`,
		},
		{
			desc:        "invalid json response",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: `[{}]`,
			expected: expected{
				errorMsg: "unable to unmarshal response: [status code: 200] body: [{}] error: json: cannot unmarshal array into Go value of type map[string]internal.Record",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := servermock.NewBuilder[*Client](setupClient("")).
				Route("GET /records.json",
					mockServerResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						With("auth-id", "myAuthID").
						With("auth-password", "myAuthPassword").
						With("type", "TXT").
						With("host", "_acme-challenge").
						With("domain-name", test.zoneName),
				).
				Build(t)

			filter := RecordsFilter{
				DomainName: test.zoneName,
				Host:       "_acme-challenge",
				Type:       "TXT",
			}

			txtRecords, err := client.ListRecords(t.Context(), filter)
			// txtRecords, err := client.ListTxtRecords(t.Context(), test.zoneName, test.authFQDN)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.expected.txtRecords, txtRecords)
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
			apiResponse: "add-record.json",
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
			apiResponse: "add-record.json",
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
			apiResponse: "add-record.json",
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
			apiResponse: "add-record_error.json",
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
				errorMsg: "Failed: Invalid TTL. Choose from the list of the values we support.",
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
					mockServerResponse(test.apiResponse),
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
			zoneName:    "example.com",
			apiResponse: "delete-record.json",
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"record-id":     {"5769228"},
				},
			},
		},
		{
			desc:        "record not found",
			id:          5769000,
			zoneName:    "example.com",
			apiResponse: "delete-record_error.json",
			expected: expected{
				query: url.Values{
					"auth-id":       {"myAuthID"},
					"auth-password": {"myAuthPassword"},
					"domain-name":   {"example.com"},
					"record-id":     {"5769000"},
				},
				errorMsg: "Failed: Invalid record-id param.",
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
					mockServerResponse(test.apiResponse),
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

func TestClient_GetSyncProgress(t *testing.T) {
	type expected struct {
		progress *SyncProgress
		errorMsg string
	}

	testCases := []struct {
		desc        string
		authFQDN    string
		zoneName    string
		apiResponse string
		expected    expected
	}{
		{
			desc:        "50% sync",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: "update-status.json",
			expected:    expected{progress: &SyncProgress{Updated: 1, Total: 2}},
		},
		{
			desc:        "100% sync",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: "update-status_1.json",
			expected:    expected{progress: &SyncProgress{Complete: true, Updated: 2, Total: 2}},
		},
		{
			desc:        "status not found",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "test-zone",
			apiResponse: `[]`,
			expected:    expected{errorMsg: "no nameservers status returned"},
		},
		{
			desc:        "invalid json response",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "test-zone",
			apiResponse: `[x]`,
			expected:    expected{errorMsg: "unable to unmarshal response: [status code: 200] body: [x] error: invalid character 'x' looking for beginning of value"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := servermock.NewBuilder[*Client](setupClient("")).
				Route("GET /update-status.json",
					mockServerResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						With("auth-id", "myAuthID").
						With("auth-password", "myAuthPassword").
						With("domain-name", test.zoneName),
				).
				Build(t)

			syncProgress, err := client.GetSyncProgress(t.Context(), test.zoneName)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.expected.progress, syncProgress)
		})
	}
}

func mockServerResponse(resp string) http.Handler {
	if strings.HasSuffix(resp, ".json") {
		return servermock.ResponseFromFixture(resp)
	}

	return servermock.RawStringResponse(resp)
}
