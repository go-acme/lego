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
			With(tokenHeader, "secret"),
	)
}

func TestClient_FindZone(t *testing.T) {
	client := mockBuilder().
		Route("GET /data/dns/zone/",
			servermock.ResponseFromFixture("zones.json"),
			servermock.CheckQueryParameter().Strict().
				With("_query", `{"for_fqdn":"_acme-challenge.example.com"}`),
		).
		Build(t)

	zone, err := client.FindZone(t.Context(), "_acme-challenge.example.com")
	require.NoError(t, err)

	expected := &Zone{
		ID:       123,
		Title:    "example.com",
		Name:     "example.com",
		NameIDNA: "example.com",
		Links:    []Link{{Href: "/data/dns/record/?_query=%7B%22zone%22:%7B%22id%22:123%7D%7D", Rel: "record"}},
	}

	assert.Equal(t, expected, zone)
}

func TestClient_FindZone_notFound(t *testing.T) {
	client := mockBuilder().
		Route("GET /data/dns/zone/",
			servermock.ResponseFromFixture("zones_empty.json"),
		).
		Build(t)

	zone, err := client.FindZone(t.Context(), "_acme-challenge.example.com")
	require.NoError(t, err)

	assert.Nil(t, zone)
}

func TestClient_GetRecords(t *testing.T) {
	client := mockBuilder().
		Route("GET /data/dns/record/",
			servermock.ResponseFromFixture("records.json"),
			servermock.CheckQueryParameter().Strict().
				With("_query", `{"zone":{"id":123}}`),
		).
		Build(t)

	records, err := client.GetRecords(t.Context(), 123)
	require.NoError(t, err)

	expected := []Record{
		{
			ID:         1,
			NamePrefix: "www",
			Type:       RecordType{Title: "A"},
			RData:      "192.0.2.1",
		},
		{
			ID:         456,
			NamePrefix: "_acme-challenge",
			Type:       RecordType{Title: "TXT"},
			RData:      `"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"`,
		},
	}

	assert.Equal(t, expected, records)
}

func TestClient_CreateRecord(t *testing.T) {
	client := mockBuilder().
		Route("PATCH /data/dns/zone/123/",
			servermock.ResponseFromFixture("create_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("create_record-request.json"),
		).
		Build(t)

	record := RecordCreate{
		Name:  "_acme-challenge",
		Type:  "TXT",
		TTL:   120,
		RData: `"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"`,
	}

	err := client.CreateRecord(t.Context(), 123, record)
	require.NoError(t, err)
}

func TestClient_CreateRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("PATCH /data/dns/zone/123/",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusUnauthorized),
		).
		Build(t)

	err := client.CreateRecord(t.Context(), 123, RecordCreate{})
	require.EqualError(t, err, "HTTPUnauthorized: 401: Unauthorized")
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("PATCH /data/dns/zone/123/",
			servermock.ResponseFromFixture("delete_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("delete_record-request.json"),
		).
		Build(t)

	err := client.DeleteRecord(t.Context(), 123, 456)
	require.NoError(t, err)
}
