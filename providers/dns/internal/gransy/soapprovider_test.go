package gransy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/internal/gransy/internal/soap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// soapDispatcher routes SOAP requests to a handler according to the `SOAPAction` header.
func soapDispatcher(handlers map[string]http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		handler, ok := handlers[req.Header.Get("SOAPAction")]
		if !ok {
			http.Error(rw, "unexpected SOAPAction: "+req.Header.Get("SOAPAction"), http.StatusBadRequest)
			return
		}

		handler.ServeHTTP(rw, req)
	})
}

func soapHandler(response, request string) http.Handler {
	return servermock.CheckRequestBodyFromFixture(request).
		IgnoreWhitespace().
		Bind(servermock.ResponseFromFixture(response))
}

func mockBuilderSOAP() *servermock.Builder[*SOAPProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*SOAPProvider, error) {
			p, err := newSOAPProviderConfig(&Config{
				Login:      "user",
				Password:   "secret",
				TTL:        120,
				HTTPClient: server.Client(),
			}, soap.DefaultBaseURL)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL, _ = url.Parse(server.URL + "/soap/cmd.php?soap_format=1")

			return p, nil
		},
		servermock.CheckHeader().
			WithContentType("text/xml; charset=utf-8").
			WithAccept("text/xml"),
		servermock.CheckQueryParameter().Strict().
			With("soap_format", "1"),
	)
}

func TestSOAPProvider_Present(t *testing.T) {
	provider := mockBuilderSOAP().
		Route("POST /soap/cmd.php", soapDispatcher(map[string]http.Handler{
			`"http://subreg.cz/wsdl#Login"`:          soapHandler("soap_login.xml", "soap_login-request.xml"),
			`"http://subreg.cz/wsdl#Add_DNS_Record"`: soapHandler("soap_add_dns_record.xml", "soap_add_dns_record-request.xml"),
		})).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"abc": "173"}, provider.recordIDs)
}

func TestSOAPProvider_CleanUp(t *testing.T) {
	provider := mockBuilderSOAP().
		Route("POST /soap/cmd.php", soapDispatcher(map[string]http.Handler{
			`"http://subreg.cz/wsdl#Login"`:             soapHandler("soap_login.xml", "soap_login-request.xml"),
			`"http://subreg.cz/wsdl#Delete_DNS_Record"`: soapHandler("soap_delete_dns_record.xml", "soap_delete_dns_record-request.xml"),
		})).
		Build(t)

	provider.recordIDs["abc"] = "173"

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}
