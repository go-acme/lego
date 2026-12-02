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
			With(HeaderAPIKey, "secret"),
	)
}

func TestClient_AddChallengeRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme_challenge",
			servermock.ResponseFromFixture("response.json"),
			servermock.CheckRequestJSONBodyFromFixture("request.json"),
		).
		Build(t)

	payload := Payload{
		Name:  "_acme-challenge.example.com",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.AddChallengeRecord(t.Context(), payload)
	require.NoError(t, err)
}

func TestClient_AddChallengeRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme_challenge",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	payload := Payload{
		Name:  "_acme-challenge.example.com",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.AddChallengeRecord(t.Context(), payload)
	require.EqualError(t, err, "DNS_001: name or value is not valid, or name is a CNAME or uses other nameservers")
}

func TestClient_RemoveChallengeRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/acme_challenge/remove",
			servermock.ResponseFromFixture("response.json"),
			servermock.CheckRequestJSONBodyFromFixture("request.json"),
		).
		Build(t)

	payload := Payload{
		Name:  "_acme-challenge.example.com",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.RemoveChallengeRecord(t.Context(), payload)
	require.NoError(t, err)
}
