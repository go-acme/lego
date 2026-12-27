package api

import (
	"bytes"
	"context"
	"crypto"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api/internal/nonces"
	"github.com/go-acme/lego/v5/acme/api/internal/secure"
	"github.com/go-acme/lego/v5/acme/api/internal/sender"
	"github.com/go-acme/lego/v5/internal/hheaders"
	"github.com/go-acme/lego/v5/log"
)

const (
	maxTries     = 20
	defaultDelay = 250 * time.Millisecond
	interval     = 50 * time.Millisecond
)

type service struct {
	core *Core
}

// Core ACME/LE core API.
type Core struct {
	doer         *sender.Doer
	nonceManager *nonces.Manager
	directory    acme.Directory

	HTTPClient *http.Client

	privateKey crypto.Signer
	kid        string
	mu         sync.RWMutex

	// Experimental option:
	// Related to "the 404 bug" of Boulder/Let's Encrypt.
	// https://github.com/letsencrypt/boulder/issues/6549
	notFoundRetry bool

	common         service // Reuse a single struct instead of allocating one for each service on the heap.
	Accounts       *AccountService
	Authorizations *AuthorizationService
	Certificates   *CertificateService
	Challenges     *ChallengeService
	Orders         *OrderService
}

// New Creates a new Core.
func New(httpClient *http.Client, userAgent, caDirURL, kid string, privateKey crypto.Signer) (*Core, error) {
	doer := sender.NewDoer(httpClient, userAgent)

	// NOTE(ldez) add context as a parameter of the constructor?
	dir, err := getDirectory(context.Background(), doer, caDirURL)
	if err != nil {
		return nil, err
	}

	return newCore(httpClient, doer, dir, kid, privateKey)
}

func newCore(httpClient *http.Client, doer *sender.Doer, dir acme.Directory, kid string, privateKey crypto.Signer) (*Core, error) {
	nonceManager := nonces.NewManager(doer, dir.NewNonceURL)

	notFoundRetry, _ := strconv.ParseBool(os.Getenv("LEGO_EXPERIMENTAL_NOT_FOUND_RETRY"))

	c := &Core{
		doer:         doer,
		nonceManager: nonceManager,
		directory:    dir,

		privateKey: privateKey,
		kid:        kid,

		notFoundRetry: notFoundRetry,

		// NOTE(ldez): use the doer instead of the HTTP client? (only related to OCSP)
		HTTPClient: httpClient,
	}

	c.common.core = c
	c.Accounts = (*AccountService)(&c.common)
	c.Authorizations = (*AuthorizationService)(&c.common)
	c.Certificates = (*CertificateService)(&c.common)
	c.Challenges = (*ChallengeService)(&c.common)
	c.Orders = (*OrderService)(&c.common)

	return c, nil
}

// GetKeyAuthorization Gets the key authorization.
func (a *Core) GetKeyAuthorization(token string) (string, error) {
	thumbBytes, err := a.signer().Thumbprint()
	if err != nil {
		return "", err
	}

	// unpad the base64URL
	keyThumb := base64.RawURLEncoding.EncodeToString(thumbBytes)

	return token + "." + keyThumb, nil
}

// GetKeyThumbprint gets the SHA-256 JWK thumbprint of the account public key.
// - https://www.rfc-editor.org/info/rfc7638/
// - https://www.rfc-editor.org/info/rfc8555/#section-8.1
func (a *Core) GetKeyThumbprint() ([]byte, error) {
	return a.signer().Thumbprint()
}

// GetKID gets Key identifier (account URI).
func (a *Core) GetKID() string {
	return a.kid
}

// GetDirectory gets the ACME server directory.
func (a *Core) GetDirectory() acme.Directory {
	return a.directory
}

func (a *Core) signer() *secure.Signer {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return secure.NewSigner(a.privateKey, a.kid)
}

// setKid Sets the key identifier (account URI).
func (a *Core) setKid(kid string) {
	if kid == "" {
		return
	}

	a.mu.Lock()
	a.kid = kid
	a.mu.Unlock()
}

func (a *Core) setPrivateKey(privateKey crypto.Signer) {
	a.mu.Lock()
	a.privateKey = privateKey
	a.mu.Unlock()
}

// post performs an HTTP POST request and parses the response body as JSON,
// into the provided respBody object.
func (a *Core) post(ctx context.Context, uri string, reqBody, response any) (*http.Response, error) {
	content, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.New("failed to marshal message")
	}

	return a.retrievablePost(ctx, uri, content, response)
}

// postAsGet performs an HTTP POST ("POST-as-GET") request.
// https://www.rfc-editor.org/info/rfc8555/#section-6.3
func (a *Core) postAsGet(ctx context.Context, uri string, response any) (*http.Response, error) {
	return a.retrievablePost(ctx, uri, []byte{}, response)
}

func (a *Core) retrievablePost(ctx context.Context, uri string, content []byte, response any) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		resp, err := a.signedPost(ctx, uri, content, response)
		if err == nil {
			return resp, nil
		}

		if attempt >= maxTries {
			return resp, fmt.Errorf("giving up after %d attempt(s): %w", attempt, err)
		}

		_, isNonceError := errors.AsType[*acme.NonceError](err)
		if !isNonceError && !a.isRetryable(resp) {
			return resp, err
		}

		delay := getDelay(resp, attempt)

		log.Debug("Retry.", log.ErrorAttr(err), log.DurationAttr("duration", delay))

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()

			return resp, ctx.Err()
		case <-timer.C:
		}
	}
}

func (a *Core) signedPost(ctx context.Context, uri string, content []byte, response any) (*http.Response, error) {
	signedContent, err := a.signer().SignContent(a.nonceManager.NewNonceSource(ctx), uri, content)
	if err != nil {
		return nil, fmt.Errorf("failed to post JWS message: failed to sign content: %w", err)
	}

	signedBody := bytes.NewBufferString(signedContent.FullSerialize())

	resp, err := a.doer.Post(ctx, uri, signedBody, response, sender.ContentType("application/jose+json"))

	// nonceErr is ignored to keep the root error.
	nonce, nonceErr := nonces.GetFromResponse(resp)
	if nonceErr == nil {
		a.nonceManager.Push(nonce)
	}

	return resp, err
}

func (a *Core) isRetryable(resp *http.Response) bool {
	if resp == nil {
		return false
	}

	if a.notFoundRetry && resp.StatusCode == http.StatusNotFound {
		return true
	}

	return resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode >= http.StatusInternalServerError && resp.StatusCode != http.StatusNotImplemented)
}

func getDirectory(ctx context.Context, do *sender.Doer, caDirURL string) (acme.Directory, error) {
	var dir acme.Directory

	_, err := do.Get(ctx, caDirURL, &dir)
	if err != nil {
		return dir, fmt.Errorf("get directory at '%s': %w", caDirURL, err)
	}

	if dir.NewAccountURL == "" {
		return dir, errors.New("directory missing new registration URL")
	}

	if dir.NewOrderURL == "" {
		return dir, errors.New("directory missing new order URL")
	}

	return dir, nil
}

func getDelay(resp *http.Response, attempt int) time.Duration {
	retryAfter := hheaders.GetRetryAfter(resp)
	if retryAfter > 0 {
		return retryAfter
	}

	return time.Duration(int64(rand.Float64()*float64(interval)*float64(attempt)) + int64(defaultDelay))
}
