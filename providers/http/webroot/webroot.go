// Package webroot implements an HTTP provider for solving the HTTP-01 challenge using web server's root path.
package webroot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/go-acme/lego/v5/challenge/http01"
)

// HTTPProvider implements ChallengeProvider for `http-01` challenge.
type HTTPProvider struct {
	path string
}

// NewHTTPProvider returns a HTTPProvider instance with a configured webroot path.
func NewHTTPProvider(root string) (*HTTPProvider, error) {
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, errors.New("webroot path does not exist")
	}

	return &HTTPProvider{path: root}, nil
}

// Present makes the token available at `HTTP01ChallengePath(token)` by creating a file in the given webroot path.
func (p *HTTPProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	root, err := os.OpenRoot(p.path)
	if err != nil {
		return fmt.Errorf("could not open webroot for HTTP challenge: %w", err)
	}

	defer func() { _ = root.Close() }()

	challengeFilePath := getChallengeFilePath(token)

	err = root.MkdirAll(path.Dir(challengeFilePath), 0o755)
	if err != nil {
		return fmt.Errorf("could not create required directories in webroot for HTTP challenge: %w", err)
	}

	err = root.WriteFile(challengeFilePath, []byte(keyAuth), 0o644)
	if err != nil {
		return fmt.Errorf("could not write file in webroot for HTTP challenge: %w", err)
	}

	return nil
}

// CleanUp removes the file created for the challenge.
func (p *HTTPProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	root, err := os.OpenRoot(p.path)
	if err != nil {
		return fmt.Errorf("could not open webroot after HTTP challenge: %w", err)
	}

	defer func() { _ = root.Close() }()

	err = root.Remove(getChallengeFilePath(token))
	if err != nil {
		return fmt.Errorf("could not remove file in webroot after HTTP challenge: %w", err)
	}

	return nil
}

func getChallengeFilePath(token string) string {
	return strings.TrimPrefix(http01.ChallengePath(token), "/")
}
