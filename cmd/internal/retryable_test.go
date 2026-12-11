package internal

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/acme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_checkRetry(t *testing.T) {
	testCases := []struct {
		desc     string
		resp     *http.Response
		method   string
		status   int
		body     string
		err      error
		noResp   bool
		expected assert.BoolAssertionFunc
	}{
		{
			desc:     "network error without response",
			method:   http.MethodGet,
			noResp:   true,
			err:      errors.New("connection refused"),
			expected: assert.True,
		},
		{
			desc:     "success",
			method:   http.MethodGet,
			status:   http.StatusOK,
			body:     `{}`,
			expected: assert.False,
		},
		{
			desc:     "POST server error is not retried",
			method:   http.MethodPost,
			status:   http.StatusInternalServerError,
			body:     `{"type":"` + acme.ServerInternalErrorType + `"}`,
			expected: assert.False,
		},
		{
			desc:     "GET server error is retried",
			method:   http.MethodGet,
			status:   http.StatusInternalServerError,
			body:     `{"type":"` + acme.ServerInternalErrorType + `"}`,
			expected: assert.True,
		},
		{
			desc:     "GET rate limited is retried",
			method:   http.MethodGet,
			status:   http.StatusTooManyRequests,
			body:     `{"type":"` + acme.RateLimitedErrorType + `"}`,
			expected: assert.True,
		},
		{
			desc:     "GET bad nonce is not retried",
			method:   http.MethodGet,
			status:   http.StatusServiceUnavailable,
			body:     `{"type":"` + acme.BadNonceErrorType + `"}`,
			expected: assert.False,
		},
		{
			desc:     "GET already replaced is not retried",
			method:   http.MethodGet,
			status:   http.StatusServiceUnavailable,
			body:     `{"type":"` + acme.AlreadyReplacedErrorType + `"}`,
			expected: assert.False,
		},
		{
			desc:     "GET client error is not retried",
			method:   http.MethodGet,
			status:   http.StatusNotFound,
			body:     `{"type":"` + acme.MalformedErrorType + `"}`,
			expected: assert.False,
		},
		{
			desc:     "GET server error with invalid body is retried",
			method:   http.MethodGet,
			status:   http.StatusBadGateway,
			body:     `not json`,
			expected: assert.True,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			var resp *http.Response

			if !test.noResp {
				req := httptest.NewRequestWithContext(t.Context(), test.method, "https://example.com/", nil)

				resp = &http.Response{
					StatusCode: test.status,
					Header:     http.Header{},
					Body:       io.NopCloser(strings.NewReader(test.body)),
					Request:    req,
				}
			}

			retry, err := checkRetry(t.Context(), resp, test.err)

			require.NoError(t, err)

			test.expected(t, retry)
		})
	}
}
