package soap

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
			client, err := NewClient(DefaultBaseURL, "user", "secret")
			if err != nil {
				return nil, err
			}

			client.HTTPClient = server.Client()
			client.BaseURL, _ = url.Parse(server.URL + "/soap/cmd.php?soap_format=1")

			return client, nil
		},
		servermock.CheckHeader().
			WithContentType("text/xml; charset=utf-8").
			WithAccept("text/xml"),
		servermock.CheckQueryParameter().Strict().
			With("soap_format", "1"),
	)
}

func TestClient_ListDomains(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("domains_list.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Domains_List"`),
			servermock.CheckRequestBodyFromFixture("domains_list-request.xml").
				IgnoreWhitespace(),
		).
		Build(t)

	domains, err := client.ListDomains(mockContext(t))
	require.NoError(t, err)

	expected := []Domain{
		{Name: "example.com", Expire: "2030-02-10", Autorenew: 1},
		{Name: "example.org", Expire: "2031-05-01", Autorenew: 0},
	}

	assert.Equal(t, expected, domains)
}

func TestClient_GetDNSZone(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("get_dns_zone.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Get_DNS_Zone"`),
			servermock.CheckRequestBodyFromFixture("get_dns_zone-request.xml").
				IgnoreWhitespace(),
		).
		Build(t)

	records, err := client.GetDNSZone(mockContext(t), "example.com")
	require.NoError(t, err)

	expected := []Record{
		{ID: "160", Name: "", Type: "A", Content: "192.0.2.1", TTL: 3600},
		{ID: "161", Name: "mail", Type: "MX", Content: "smtp.example.com", Priority: 10, TTL: 1800},
		{ID: "162", Name: "_acme-challenge", Type: "TXT", Content: "txt-value"},
	}

	assert.Equal(t, expected, records)
}

func TestClient_AddDNSRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("add_dns_record.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Add_DNS_Record"`),
			servermock.CheckRequestBodyFromFixture("add_dns_record-request.xml").
				IgnoreWhitespace(),
		).
		Build(t)

	record := Record{Name: "_acme-challenge", Type: "TXT", Content: "txt-value", TTL: 120}

	id, err := client.AddDNSRecord(mockContext(t), "example.com", record)
	require.NoError(t, err)

	assert.Equal(t, "173", id)
}

func TestClient_AddDNSRecord_noID(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("modify_dns_record.xml"),
		).
		Build(t)

	_, err := client.AddDNSRecord(mockContext(t), "example.com", Record{})
	require.EqualError(t, err, "no record ID provided by the server")
}

func TestClient_AddDNSRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("error.xml"),
		).
		Build(t)

	_, err := client.AddDNSRecord(mockContext(t), "example.com", Record{})
	require.EqualError(t, err, "major: 500, minor: 101, message: Invalid login or password")
}

func TestClient_ModifyDNSRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("modify_dns_record.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Modify_DNS_Record"`),
			servermock.CheckRequestBodyFromFixture("modify_dns_record-request.xml").
				IgnoreWhitespace(),
		).
		Build(t)

	record := Record{ID: "160", Type: "TXT", Content: "new-value", TTL: 300}

	err := client.ModifyDNSRecord(mockContext(t), "example.com", record)
	require.NoError(t, err)
}

func TestClient_DeleteDNSRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("delete_dns_record.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Delete_DNS_Record"`),
			servermock.CheckRequestBodyFromFixture("delete_dns_record-request.xml").
				IgnoreWhitespace(),
		).
		Build(t)

	err := client.DeleteDNSRecord(mockContext(t), "example.com", "160")
	require.NoError(t, err)
}
