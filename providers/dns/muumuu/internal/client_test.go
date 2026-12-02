package internal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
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

func TestClient_GetDomains(t *testing.T) {
	client := mockBuilder().
		Route("GET /me/domains",
			servermock.ResponseFromFixture("domains.json"),
			servermock.CheckQueryParameter().Strict().
				With("fqdn", "example.com"),
		).
		Build(t)

	query := DomainsQuery{
		FQDN: "example.com",
	}

	domains, err := client.GetDomains(t.Context(), query)
	require.NoError(t, err)

	expected := []Domain{{
		ID:         "MU00000001",
		SLD:        "example",
		TLD:        "com",
		Fqdn:       "example.com",
		State:      "active",
		SetupState: "acquired",
		Registrar:  "onamae",
	}}

	assert.Equal(t, expected, domains)
}

func TestClient_CreateRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /me/domains/MU00000001/dns-records",
			servermock.ResponseFromFixture("create_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("create_record-request.json"),
		).
		Build(t)

	record := Record{
		Fqdn:  "_acme-challenge.example.com.",
		Type:  "TXT",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:   120,
	}

	result, err := client.CreateRecord(t.Context(), "MU00000001", record)
	require.NoError(t, err)

	expected := &Record{
		ID:    1,
		Fqdn:  "_acme-challenge.example.com.",
		Type:  "TXT",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:   120,
	}

	assert.Equal(t, expected, result)
}

func TestClient_CreateRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /me/domains/MU00000001/dns-records",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	record := Record{
		Fqdn:  "_acme-challenge.example.com.",
		Type:  "TXT",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:   120,
	}

	_, err := client.CreateRecord(t.Context(), "MU00000001", record)
	require.EqualError(t, err, "bad_request: Invalid request parameters")
}

func TestClient_DeleteDomain(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /me/domains/MU00000001/dns-records/1",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
		).
		Build(t)

	err := client.DeleteDomain(t.Context(), "MU00000001", 1)
	require.NoError(t, err)
}
