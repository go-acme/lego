package internal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/require"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client, err := NewClient("secret")
			if err != nil {
				return nil, err
			}

			client.BaseURL, _ = url.Parse(server.URL)
			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer secret"),
	)
}

func TestClient_AddChallengeRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme/present",
			servermock.ResponseFromFixture("response.json"),
			servermock.CheckRequestJSONBodyFromFixture("request_payload.json"),
		).
		Build(t)

	payload := Payload{
		FQDN:  "_acme-challenge.example.com.",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.AddChallengeRecord(t.Context(), payload)
	require.NoError(t, err)
}

func TestClient_AddChallengeRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme/present",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusUnauthorized),
		).
		Build(t)

	payload := Payload{
		FQDN:  "_acme-challenge.example.com.",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.AddChallengeRecord(t.Context(), payload)
	require.EqualError(t, err, "unauthorized: reason")
}

func TestClient_RemoveChallengeRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme/cleanup",
			servermock.ResponseFromFixture("response.json"),
			servermock.CheckRequestJSONBodyFromFixture("request_payload.json"),
		).
		Build(t)

	payload := Payload{
		FQDN:  "_acme-challenge.example.com.",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.RemoveChallengeRecord(t.Context(), payload)
	require.NoError(t, err)
}
