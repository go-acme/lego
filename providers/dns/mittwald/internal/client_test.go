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

const (
	projectID    = "c7e7cea6-34b0-4b7d-adc7-1b46e3aaca57"
	domainID     = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	parentZoneID = "cc3993d4-8db0-4b32-b38c-059e4446cb9a"
	newZoneID    = "d85ad8f2-0506-4503-9d30-4484a46445bb"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client := NewClient("secret")
			client.HTTPClient = server.Client()
			client.BaseURL, _ = url.Parse(server.URL)

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer secret"),
	)
}

func TestClient_ListDomains(t *testing.T) {
	client := mockBuilder().
		Route("GET /domains",
			servermock.ResponseFromFixture("domain_list_domains.json"),
		).
		Build(t)

	domains, err := client.ListDomains(t.Context())
	require.NoError(t, err)

	require.Len(t, domains, 1)

	expected := []Domain{{
		Domain:    "example.com",
		DomainID:  domainID,
		ProjectID: projectID,
	}}

	assert.Equal(t, expected, domains)
}

func TestClient_ListDomains_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /domains",
			servermock.ResponseFromFixture("error_client.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	_, err := client.ListDomains(t.Context())
	require.EqualError(t, err, "[status code 400] ValidationError: Validation failed [format: should be string (.address.street, email)]")
}

func TestClient_ListDNSZones(t *testing.T) {
	client := mockBuilder().
		Route("GET /projects/c7e7cea6-34b0-4b7d-adc7-1b46e3aaca57/dns-zones",
			servermock.ResponseFromFixture("dns_list_dns_zones.json"),
		).
		Build(t)

	zones, err := client.ListDNSZones(t.Context(), projectID)
	require.NoError(t, err)

	require.Len(t, zones, 1)

	expected := []DNSZone{{
		ID:     parentZoneID,
		Domain: "example.com",
		RecordSet: &RecordSet{
			TXT: &TXTRecord{},
		},
	}}

	assert.Equal(t, expected, zones)
}

func TestClient_GetDNSZone(t *testing.T) {
	client := mockBuilder().
		Route("GET /dns-zones/cc3993d4-8db0-4b32-b38c-059e4446cb9a",
			servermock.ResponseFromFixture("dns_get_dns_zone.json"),
		).
		Build(t)

	zone, err := client.GetDNSZone(t.Context(), parentZoneID)
	require.NoError(t, err)

	expected := &DNSZone{
		ID:     parentZoneID,
		Domain: "example.com",
		RecordSet: &RecordSet{
			TXT: &TXTRecord{},
		},
	}

	assert.Equal(t, expected, zone)
}

func TestClient_CreateDNSZone(t *testing.T) {
	client := mockBuilder().
		Route("POST /projects/c7e7cea6-34b0-4b7d-adc7-1b46e3aaca57/dns-zones",
			servermock.ResponseFromFixture("dns_create_dns_zone.json"),
			servermock.CheckRequestJSONBodyFromFixture("dns_create_dns_zone-request.json"),
		).
		Build(t)

	request := CreateDNSZoneRequest{
		Name:         "_acme-challenge",
		ParentZoneID: parentZoneID,
	}

	zone, err := client.CreateDNSZone(t.Context(), projectID, request)
	require.NoError(t, err)

	expected := &DNSZone{
		ID: newZoneID,
	}

	assert.Equal(t, expected, zone)
}

func TestClient_UpdateTXTRecord(t *testing.T) {
	client := mockBuilder().
		Route("PUT /dns-zones/my-zone-id/record-sets/txt",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
			servermock.CheckRequestJSONBodyFromFixture("dns_update_record_set-request.json"),
		).
		Build(t)

	record := TXTRecord{
		Settings: Settings{
			TTL: TTL{Seconds: 300},
		},
		Entries: []string{"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"},
	}

	err := client.UpdateTXTRecord(t.Context(), "my-zone-id", record)
	require.NoError(t, err)
}

func TestClient_DeleteDNSZone(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns-zones/my-zone-id",
			servermock.Noop(),
		).
		Build(t)

	err := client.DeleteDNSZone(t.Context(), "my-zone-id")
	require.NoError(t, err)
}

func TestClient_DeleteDNSZone_error(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns-zones/my-zone-id",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	err := client.DeleteDNSZone(t.Context(), "my-zone-id")
	assert.EqualError(t, err, "[status code 500] InternalServerError: Something went wrong")
}
