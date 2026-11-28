package internal

import (
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
