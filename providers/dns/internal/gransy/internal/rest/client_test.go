package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client, err := NewClient(server.URL, "secret")
			if err != nil {
				return nil, err
			}

			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithAccept("application/json").
			WithAuthorization("Bearer secret"),
	)
}

func TestClient_ListDomains(t *testing.T) {
	client := mockBuilder().
		Route("GET /domains",
			servermock.ResponseFromFixture("domains.json"),
		).
		Build(t)

	domains, err := client.ListDomains(t.Context())
	require.NoError(t, err)

	expected := []Domain{
		{Name: "example.com", Expire: "2030-02-10", Autorenew: "1"},
		{Name: "example.org", Expire: "2031-05-01", Autorenew: "0"},
	}

	assert.Equal(t, expected, domains)
}

func TestClient_ListDomains_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /domains",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusUnauthorized),
		).
		Build(t)

	_, err := client.ListDomains(t.Context())
	require.EqualError(t, err, "major: 500, minor: 104, message: Incorrect authorization token")
}

func TestClient_ListDomains_unexpectedError(t *testing.T) {
	client := mockBuilder().
		Route("GET /domains",
			servermock.RawStringResponse("Bad Gateway").
				WithStatusCode(http.StatusBadGateway),
		).
		Build(t)

	_, err := client.ListDomains(t.Context())
	require.EqualError(t, err, "unexpected status code: [status code: 502] body: Bad Gateway")
}

func TestClient_GetRecords(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/example.com",
			servermock.ResponseFromFixture("records.json"),
		).
		Build(t)

	records, err := client.GetRecords(t.Context(), "example.com")
	require.NoError(t, err)

	expected := []Record{
		{ID: "160", Name: "", Type: "A", Content: "192.0.2.1", TTL: 3600},
		{ID: "161", Name: "mail", Type: "MX", Content: "smtp.example.com", Priority: 10, TTL: 1800},
		{ID: "162", Name: "_acme-challenge", Type: "TXT", Content: "txt-value"},
	}

	assert.Equal(t, expected, records)
}

func TestClient_GetRecords_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/example.com",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	_, err := client.GetRecords(t.Context(), "example.com")
	require.EqualError(t, err, "major: 500, minor: 104, message: Incorrect authorization token")
}

func TestClient_CreateRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/example.com/record",
			servermock.ResponseFromFixture("create_record.json"),
			servermock.CheckHeader().
				WithContentType("application/json"),
			servermock.CheckRequestJSONBodyFromFixture("create_record-request.json"),
		).
		Build(t)

	record := Record{Name: "_acme-challenge", Type: "TXT", Content: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY", TTL: 120}

	id, err := client.CreateRecord(t.Context(), "example.com", record)
	require.NoError(t, err)

	assert.Equal(t, "173", id)
}

func TestClient_CreateRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/example.com/record",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	_, err := client.CreateRecord(t.Context(), "example.com", Record{})
	require.EqualError(t, err, "major: 500, minor: 104, message: Incorrect authorization token")
}

func TestClient_UpdateRecord(t *testing.T) {
	client := mockBuilder().
		Route("PUT /dns/example.com/record/160",
			servermock.ResponseFromFixture("empty.json"),
			servermock.CheckHeader().
				WithContentType("application/json"),
			servermock.CheckRequestJSONBodyFromFixture("update_record-request.json"),
		).
		Build(t)

	record := Record{Type: "TXT", Content: "new-value", TTL: 300}

	err := client.UpdateRecord(t.Context(), "example.com", "160", record)
	require.NoError(t, err)
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns/example.com/record/160",
			servermock.ResponseFromFixture("empty.json"),
		).
		Build(t)

	err := client.DeleteRecord(t.Context(), "example.com", "160")
	require.NoError(t, err)
}

func TestClient_DeleteRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns/example.com/record/160",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	err := client.DeleteRecord(t.Context(), "example.com", "160")
	require.EqualError(t, err, "major: 500, minor: 104, message: Incorrect authorization token")
}
