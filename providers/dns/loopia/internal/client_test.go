package internal

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	exampleDomain    = "example.com"
	exampleSubDomain = "_acme-challenge"
	exampleRdata     = "LHDhK3oGRvkiefQnx7OOczTY5Tic_xZ6HcMOc_gmtoM"
)

func mockBuilder(password string) *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client := NewClient("apiuser", password)
			client.HTTPClient = server.Client()
			client.BaseURL = server.URL + "/"

			return client, nil
		},
		servermock.CheckHeader().WithContentType("text/xml"),
	)
}

func TestClient_AddZoneRecord(t *testing.T) {
	testCases := []struct {
		desc     string
		password string
		domain   string
		request  string
		response string
		err      string
	}{
		{
			desc:     "auth ok",
			password: "goodpassword",
			domain:   exampleDomain,
			request:  "addZoneRecordGoodAuth.xml",
			response: "responseOk.xml",
		},
		{
			desc:     "auth error",
			password: "badpassword",
			domain:   exampleDomain,
			request:  "addZoneRecordBadAuth.xml",
			response: "responseAuthError.xml",
			err:      "authentication error",
		},
		{
			desc:     "unknown error",
			password: "goodpassword",
			domain:   "badexample.com",
			request:  "addZoneRecordNonValidDomain.xml",
			response: "responseUnknownError.xml",
			err:      `unknown error: "UNKNOWN_ERROR"`,
		},
		{
			desc:     "empty response",
			password: "goodpassword",
			domain:   "empty.com",
			request:  "addZoneRecordEmptyResponse.xml",
			response: "",
			err:      "unmarshal error: EOF",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := mockBuilder(test.password).
				Route("POST /",
					mockServerResponse(test.response),
					checkRequest(test.request)).
				Build(t)

			err := client.AddTXTRecord(t.Context(), test.domain, exampleSubDomain, 123, "TXTrecord")
			if test.err == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.EqualError(t, err, test.err)
			}
		})
	}
}

func TestClient_RemoveSubdomain(t *testing.T) {
	testCases := []struct {
		desc     string
		password string
		domain   string
		request  string
		response string
		err      string
	}{
		{
			desc:     "auth ok",
			password: "goodpassword",
			domain:   exampleDomain,
			request:  "removeSubdomainGoodAuth.xml",
			response: "responseOk.xml",
		},
		{
			desc:     "auth error",
			password: "badpassword",
			domain:   exampleDomain,
			request:  "removeSubdomainBadAuth.xml",
			response: "responseAuthError.xml",
			err:      "authentication error",
		},
		{
			desc:     "unknown error",
			password: "goodpassword",
			domain:   "badexample.com",
			request:  "removeSubdomainNonValidDomain.xml",
			response: "responseUnknownError.xml",
			err:      `unknown error: "UNKNOWN_ERROR"`,
		},
		{
			desc:     "empty response",
			password: "goodpassword",
			domain:   "empty.com",
			request:  "removeSubdomainEmptyResponse.xml",
			response: "",
			err:      "unmarshal error: EOF",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := mockBuilder(test.password).
				Route("POST /",
					mockServerResponse(test.response),
					checkRequest(test.request)).
				Build(t)

			err := client.RemoveSubdomain(t.Context(), test.domain, exampleSubDomain)
			if test.err == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.EqualError(t, err, test.err)
			}
		})
	}
}

func TestClient_RemoveZoneRecord(t *testing.T) {
	testCases := []struct {
		desc     string
		password string
		domain   string
		request  string
		response string
		err      string
	}{
		{
			desc:     "auth ok",
			password: "goodpassword",
			domain:   exampleDomain,
			request:  "removeRecordGoodAuth.xml",
			response: "responseOk.xml",
		},
		{
			desc:     "auth error",
			password: "badpassword",
			domain:   exampleDomain,
			request:  "removeRecordBadAuth.xml",
			response: "responseAuthError.xml",
			err:      "authentication error",
		},
		{
			desc:     "unknown error",
			password: "goodpassword",
			domain:   "badexample.com",
			request:  "removeRecordNonValidDomain.xml",
			response: "responseUnknownError.xml",
			err:      `unknown error: "UNKNOWN_ERROR"`,
		},
		{
			desc:     "empty response",
			password: "goodpassword",
			domain:   "empty.com",
			request:  "removeRecordEmptyResponse.xml",
			response: "",
			err:      "unmarshal error: EOF",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			client := mockBuilder(test.password).
				Route("POST /",
					mockServerResponse(test.response),
					checkRequest(test.request)).
				Build(t)

			err := client.RemoveTXTRecord(t.Context(), test.domain, exampleSubDomain, 12345678)
			if test.err == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.EqualError(t, err, test.err)
			}
		})
	}
}

func TestClient_GetZoneRecord(t *testing.T) {
	client := mockBuilder("goodpassword").
		Route("POST /",
			mockServerResponse("getZoneRecordsResponse.xml"),
			checkRequest("getZoneRecords.xml"),
		).
		Build(t)

	recordObjs, err := client.GetTXTRecords(t.Context(), exampleDomain, exampleSubDomain)
	require.NoError(t, err)

	expected := []RecordObj{
		{
			Type:     "TXT",
			TTL:      300,
			Priority: 0,
			Rdata:    exampleRdata,
			RecordID: 12345678,
		},
	}
	assert.Equal(t, expected, recordObjs)
}

func TestClient_rpcCall_404(t *testing.T) {
	client := mockBuilder("apipassword").
		Route("POST /",
			servermock.RawStringResponse("<?xml version='1.0' encoding='UTF-8'?>").
				WithStatusCode(http.StatusNotFound)).
		Build(t)

	call := &methodCall{
		MethodName: "dummyMethod",
		Params: []param{
			paramString{Value: "test1"},
		},
	}

	err := client.rpcCall(t.Context(), call, &responseString{})
	require.EqualError(t, err, "unexpected status code: [status code: 404] body: <?xml version='1.0' encoding='UTF-8'?>")
}

func TestClient_rpcCall_RPCError(t *testing.T) {
	client := mockBuilder("apipassword").
		Route("POST /",
			mockServerResponse("responseRPCError.xml")).
		Build(t)

	call := &methodCall{
		MethodName: "getDomains",
		Params: []param{
			paramString{Value: "test1"},
		},
	}

	err := client.rpcCall(t.Context(), call, &responseString{})
	require.EqualError(t, err, "RPC Error: (201) Method signature error: 42")
}

func TestRecordObj_unmarshallFaulty(t *testing.T) {
	testCases := []struct {
		desc string
		xml  string
	}{
		{
			desc: "faulty name",
			xml:  "<name>name<name>",
		},
		{
			desc: "faulty string",
			xml:  "<value><string>foo<string></value>",
		},
		{
			desc: "faulty int",
			xml:  "<value><int>1<int></value>",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			resp := &RecordObj{}

			err := xml.Unmarshal([]byte(test.xml), resp)
			require.Error(t, err)
		})
	}
}

func checkRequest(req string) servermock.Link {
	if strings.HasSuffix(req, ".xml") {
		return servermock.CheckRequestBodyFromFixture(req).IgnoreWhitespace()
	}

	return servermock.CheckRequestBody(req)
}

func mockServerResponse(resp string) http.Handler {
	if strings.HasSuffix(resp, ".xml") {
		return servermock.ResponseFromFixture(resp)
	}

	return servermock.RawStringResponse(resp)
}
