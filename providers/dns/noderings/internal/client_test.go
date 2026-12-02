package internal

import (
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
			client, err := NewClient("secret", "org1")
			if err != nil {
				return nil, err
			}

			client.BaseURL, _ = url.Parse(server.URL)
			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer secret").
			With(headerOrganizationID, "org1"),
	)
}

func TestClient_ListZones(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/zones",
			servermock.ResponseFromFixture("zones.json"),
			servermock.CheckQueryParameter().Strict().
				With("page", "1").
				With("pageSize", "100"),
		).
		Build(t)

	pager := &Pager{
		Page: 1,
		Size: 100,
	}

	result, err := client.ListZones(t.Context(), pager)
	require.NoError(t, err)

	expected := &ZonesResponse{
		Zones: []Zone{
			{ID: "z123", Name: "example.com", State: "ACTIVE"},
			{ID: "zone-2", Name: "example.org", State: "ACTIVE"},
		},
		TotalCount: "2",
	}

	assert.Equal(t, expected, result)
}

func TestClient_ListRecords(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns/zones/z123/records",
			servermock.ResponseFromFixture("records.json"),
			servermock.CheckQueryParameter().Strict().
				With("page", "1").
				With("pageSize", "100").
				With("type", "TXT").
				With("name", "_acme-challenge"),
		).
		Build(t)

	pager := &Pager{
		Page: 1,
		Size: 100,
	}

	filter := &RecordFilter{
		Name: "_acme-challenge",
		Type: "TXT",
	}

	result, err := client.ListRecords(t.Context(), "z123", filter, pager)
	require.NoError(t, err)

	expected := &RecordsResponse{
		Records: []Record{
			{
				Name: "_acme-challenge.www",
				Type: "TXT",
				TTL:  "120",
				Data: []string{`"foo"`},
			},
			{
				Name: "_acme-challenge",
				Type: "TXT",
				TTL:  "120",
				Data: []string{`"other"`},
			},
		},
		TotalCount: "2",
	}

	assert.Equal(t, expected, result)
}

func TestClient_UpsertRecord(t *testing.T) {
	client := mockBuilder().
		Route("PUT /dns/zones/z123/records",
			servermock.ResponseFromFixture("upsert_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("upsert_record-request.json"),
		).
		Build(t)

	record := Record{
		Name: "_acme-challenge",
		Type: "TXT",
		TTL:  "120",
		Data: []string{`"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"`},
	}

	result, err := client.UpsertRecord(t.Context(), "z123", record)
	require.NoError(t, err)

	expected := &Record{
		Name: "_acme-challenge",
		Type: "TXT",
		TTL:  "120",
		Data: []string{`"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"`},
	}

	assert.Equal(t, expected, result)
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns/zones/z123/records",
			servermock.ResponseFromFixture("delete_record.json"),
			servermock.CheckQueryParameter().Strict().
				With("name", "_acme-challenge").
				With("type", "TXT"),
		).
		Build(t)

	filter := &RecordFilter{
		Name: "_acme-challenge",
		Type: "TXT",
	}

	err := client.DeleteRecord(t.Context(), "z123", filter)
	require.NoError(t, err)
}
