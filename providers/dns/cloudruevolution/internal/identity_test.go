package internal

import (
	"context"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockTokenSource(ctx context.Context) *servermock.Builder[*TokenSource] {
	return servermock.NewBuilder[*TokenSource](
		func(server *httptest.Server) (*TokenSource, error) {
			ts, err := NewTokenSource(ctx, "user", "secret")
			if err != nil {
				return nil, err
			}

			ts.BaseURL, _ = url.Parse(server.URL)
			ts.HTTPClient = server.Client()

			return ts, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders(),
	)
}

func TestNewTokenSource_missingCredentials(t *testing.T) {
	testCases := []struct {
		desc     string
		keyID    string
		secret   string
		expected string
	}{
		{
			desc:   "missing credentials",
			keyID:  "",
			secret: "",
		},
		{
			desc:   "missing key ID",
			keyID:  "",
			secret: "secret",
		},
		{
			desc:   "missing secret",
			keyID:  "user",
			secret: "",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			_, err := NewTokenSource(t.Context(), test.keyID, test.secret)
			require.EqualError(t, err, "credentials missing")
		})
	}
}

func TestTokenSource_Token(t *testing.T) {
	ts := mockTokenSource(t.Context()).
		Route("POST /auth/token",
			servermock.ResponseFromFixture("auth.json"),
			servermock.CheckRequestJSONBodyFromFixture("auth-request.json"),
		).
		Build(t)

	token, err := ts.Token()
	require.NoError(t, err)

	assert.Equal(t, "secrettoken", token.AccessToken)
	assert.Equal(t, "Bearer", token.TokenType)
	assert.EqualValues(t, 3600, token.ExpiresIn)
	assert.WithinDuration(t, time.Now().Add(3600*time.Second), token.Expiry, 2*time.Second)
}

func TestTokenSource_Token_error(t *testing.T) {
	ts := mockTokenSource(t.Context()).
		Route("POST /auth/token",
			servermock.ResponseFromFixture("auth-error.json").
				WithStatusCode(401),
		).
		Build(t)

	_, err := ts.Token()
	require.EqualError(t, err, "3: get token by client_id/secret: get access key by client_id: (key_id) is invalid argument: key_id does not match required format")
}
