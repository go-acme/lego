package internal

import (
	"net/http"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Authenticate(t *testing.T) {
	client := mockBuilder().
		Route("POST /pub/account/authentication",
			servermock.ResponseFromFixture("authentication.json"),
			servermock.CheckRequestJSONBodyFromFixture("authentication-request.json"),
		).
		Build(t)

	token, err := client.Authenticate(t.Context())
	require.NoError(t, err)

	expected := &Token{
		Token:        "secret-token",
		ExpiresAt:    "2026-12-16 12:00:00",
		UserID:       "12345",
		Username:     "user",
		PrimaryEmail: "user@example.com",
		Grants:       []string{"ACCOUNT_DNS"},
	}

	assert.Equal(t, expected, token)
}

func TestClient_Authenticate_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /pub/account/authentication",
			servermock.ResponseFromFixture("authentication-error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	_, err := client.Authenticate(t.Context())
	require.EqualError(t, err, "500: AUTH_FAILED")
}

func TestClient_CreateAuthenticatedContext(t *testing.T) {
	client := mockBuilder().
		Route("POST /pub/account/authentication",
			servermock.ResponseFromFixture("authentication.json"),
			servermock.CheckRequestJSONBodyFromFixture("authentication-request.json"),
		).
		Build(t)

	ctx, err := client.CreateAuthenticatedContext(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "secret-token", getToken(ctx))
}
