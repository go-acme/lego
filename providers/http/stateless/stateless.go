// Package stateless implements an HTTP provider for solving the HTTP-01 challenge in "stateless" mode.
//
// The web server must be configured to answer `/.well-known/acme-challenge/<token>` requests with `<token>.<account key thumbprint>`,
// so nothing has to be created, served, or removed by the client.
package stateless

import (
	"context"
	"errors"
	"strings"
)

// HTTPProvider implements ChallengeProvider for `http-01` challenge.
type HTTPProvider struct{}

// NewHTTPProvider returns a HTTPProvider instance.
func NewHTTPProvider() *HTTPProvider {
	return &HTTPProvider{}
}

// Present checks the key authorization format but doesn't expose anything:
// the web server is expected to already answer the challenge.
func (p *HTTPProvider) Present(_ context.Context, _, token, keyAuth string) error {
	if !strings.HasPrefix(keyAuth, token+".") {
		return errors.New("stateless: invalid key authorization: it must start with the token")
	}

	return nil
}

// CleanUp does nothing, nothing was created by Present.
func (p *HTTPProvider) CleanUp(_ context.Context, _, _, _ string) error {
	return nil
}
