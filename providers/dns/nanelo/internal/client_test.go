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
			With(APIKeyHeader, "secret"),
	)
}

func TestClient_ListZones(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/getzones",
			servermock.ResponseFromFixture("getzones.json"),
		).
		Build(t)

	zones, err := client.ListZones(t.Context())
	require.NoError(t, err)

	expected := []string{"example.org", "example.com"}

	assert.Equal(t, expected, zones)
}

func TestClient_ListZones_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/getzones",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	_, err := client.ListZones(t.Context())
	require.EqualError(t, err, "400: Invalid API Key. You can find the API documentation at nanelo.com/docs")
}

func TestClient_ListRecords(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/getrecords",
			servermock.ResponseFromFixture("getrecords.json"),
			servermock.CheckQueryParameter().Strict().
				With("domain", "example.com"),
		).
		Build(t)

	records, err := client.ListRecords(t.Context(), "example.com")
	require.NoError(t, err)

	expected := []Record{
		{Name: "www.example.org", Type: "A", Value: "192.0.2.10", TTL: 3600},
		{Name: "mail.example.org", Type: "MX", Value: "mail.example.org", TTL: 3600},
	}

	assert.Equal(t, expected, records)
}

func TestClient_AddRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/addrecord",
			servermock.ResponseFromFixture("addrecord.json"),
			servermock.CheckForm().Strict().
				With("domain", "example.com").
				With("name", "_acme-challenge.example.com").
				With("ttl", "120").
				With("type", "TXT").
				With("value", "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"),
			servermock.CheckHeader().
				WithContentTypeFromURLEncoded(),
		).
		Build(t)

	record := Record{
		Name:  "_acme-challenge.example.com",
		Type:  "TXT",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:   120,
	}

	err := client.AddRecord(t.Context(), "example.com", record)
	require.NoError(t, err)
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/deleterecord",
			servermock.ResponseFromFixture("deleterecord.json"),
			servermock.CheckForm().Strict().
				With("domain", "example.com").
				With("name", "_acme-challenge.example.com").
				With("type", "TXT").
				With("value", "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"),
			servermock.CheckHeader().
				WithContentTypeFromURLEncoded(),
		).
		Build(t)

	record := Record{
		Name:  "_acme-challenge.example.com",
		Type:  "TXT",
		Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.DeleteRecord(t.Context(), "example.com", record)
	require.NoError(t, err)
}
