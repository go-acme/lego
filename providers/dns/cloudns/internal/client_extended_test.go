package internal

import (
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
			desc:        "zone found",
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
			desc:        "zone not found",
			zoneName:    "example.com",
			apiResponse: ``,
			expected: expected{
				errorMsg: "zone example.com not found",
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
					ServerResponse(test.apiResponse),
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

func TestClient_ListTxtRecord(t *testing.T) {
	type expected struct {
		txtRecords []Record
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
			desc:        "record found",
			authFQDN:    "_acme-challenge.example.com.",
			zoneName:    "example.com",
			apiResponse: "records.json",
			expected: expected{
				txtRecords: []Record{
					{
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
			desc:     "no record found",
			authFQDN: "_acme-challenge.example.com.",
			zoneName: "example.com",

			apiResponse: "records_1.json",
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
					ServerResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						With("auth-id", "myAuthID").
						With("auth-password", "myAuthPassword").
						With("type", "TXT").
						With("host", "_acme-challenge").
						With("domain-name", test.zoneName),
				).
				Build(t)

			txtRecords, err := client.ListTxtRecords(t.Context(), test.zoneName, test.authFQDN)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.expected.txtRecords, txtRecords)
			}
		})
	}
}

func TestClient_GetUpdateStatus(t *testing.T) {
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
					ServerResponse(test.apiResponse),
					servermock.CheckQueryParameter().Strict().
						With("auth-id", "myAuthID").
						With("auth-password", "myAuthPassword").
						With("domain-name", test.zoneName),
				).
				Build(t)

			syncProgress, err := client.GetUpdateStatus(t.Context(), test.zoneName)

			if test.expected.errorMsg != "" {
				require.EqualError(t, err, test.expected.errorMsg)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.expected.progress, syncProgress)
		})
	}
}
