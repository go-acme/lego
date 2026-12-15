package servermock

import (
	"net/http"
	"net/http/httptest"
	"net/url"
)

type redirectTransport struct {
	serverURL *url.URL
	next      http.RoundTripper
}

func newRedirectTransport(server *httptest.Server) *redirectTransport {
	serverURL, _ := url.Parse(server.URL)

	return &redirectTransport{
		serverURL: serverURL,
		next:      server.Client().Transport,
	}
}

func (r *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = r.serverURL.Scheme
	req.URL.Host = r.serverURL.Host

	return r.next.RoundTrip(req)
}

func (r *redirectTransport) wrap(server *httptest.Server) *http.Client {
	client := server.Client()

	backup := client.Transport
	r.next = backup

	client.Transport = r

	return client
}

// RedirectedClient creates a client with a round tripper that force the client to use the test server.
func RedirectedClient(server *httptest.Server) *http.Client {
	redirect := newRedirectTransport(server)

	return redirect.wrap(server)
}
