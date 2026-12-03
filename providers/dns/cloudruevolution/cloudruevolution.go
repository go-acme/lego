// Package cloudruevolution implements a DNS provider for solving the DNS-01 challenge using Cloud.ru Evolution DNS.
package cloudruevolution

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/internal/wait"
	"github.com/go-acme/lego/v5/platform/env"
	"github.com/go-acme/lego/v5/providers/dns/cloudruevolution/internal"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"golang.org/x/oauth2"
)

// Environment variables names.
const (
	envNamespace = "CLOUDRU_EVOLUTION_"

	EnvKeyID     = envNamespace + "KEY_ID"
	EnvSecret    = envNamespace + "SECRET"
	EnvProjectID = envNamespace + "PROJECT_ID"

	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	KeyID     string
	Secret    string
	ProjectID string

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
	HTTPClient         *http.Client
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
		TTL:                env.GetOrDefaultInt(EnvTTL, dns01.DefaultTTL),
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, 5*time.Minute),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, 10*time.Second),
		HTTPClient: &http.Client{
			Timeout: env.GetOrDefaultSecond(EnvHTTPTimeout, 30*time.Second),
		},
	}
}

// DNSProvider implements the challenge.Provider interface.
type DNSProvider struct {
	config *Config
	client *internal.Client

	recordIDs   map[string]string
	recordIDsMu sync.Mutex
}

// NewDNSProvider returns a DNSProvider instance configured for Cloud.ru Evolution DNS.
// Credentials must be passed in the environment variables:
// CLOUDRU_EVOLUTION_KEY_ID, CLOUDRU_EVOLUTION_SECRET, and CLOUDRU_EVOLUTION_PROJECT_ID.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvKeyID, EnvSecret, EnvProjectID)
	if err != nil {
		return nil, fmt.Errorf("cloudruevolution: %w", err)
	}

	config := NewDefaultConfig()
	config.KeyID = values[EnvKeyID]
	config.Secret = values[EnvSecret]
	config.ProjectID = values[EnvProjectID]

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for Cloud.ru Evolution DNS.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("cloudruevolution: the configuration of the DNS provider is nil")
	}

	if config.KeyID == "" || config.Secret == "" || config.ProjectID == "" {
		return nil, errors.New("cloudruevolution: credentials missing")
	}

	ctx := context.Background()

	tokenSource, err := internal.NewTokenSource(ctx, config.KeyID, config.Secret)
	if err != nil {
		return nil, fmt.Errorf("cloudruevolution: %w", err)
	}

	if config.HTTPClient != nil {
		tokenSource.HTTPClient = config.HTTPClient
	}

	return newDNSProviderConfig(config, tokenSource)
}

func newDNSProviderConfig(config *Config, tokenSource oauth2.TokenSource) (*DNSProvider, error) {
	ctx := context.Background()

	if config.HTTPClient != nil {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, config.HTTPClient)
	}

	return &DNSProvider{
		config:    config,
		client:    internal.NewClient(clientdebug.Wrap(oauth2.NewClient(ctx, tokenSource))),
		recordIDs: make(map[string]string),
	}, nil
}

// Present creates a TXT record using the specified parameters.
func (d *DNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("cloudruevolution: could not find zone for domain %q: %w", domain, err)
	}

	zone, err := d.findZone(ctx, authZone)
	if err != nil {
		return fmt.Errorf("cloudruevolution: %w", err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("cloudruevolution: %w", err)
	}

	record := internal.PublicRecord{
		PublicZoneID: zone.ID,
		Name:         subDomain,
		Type:         "txt",
		Values:       []string{info.Value},
		TTL:          d.config.TTL,
	}

	operation, err := d.client.CreatePublicRecord(ctx, record)
	if err != nil {
		return fmt.Errorf("cloudruevolution: create record: %w", err)
	}

	operation, err = d.waitOperation(ctx, operation)
	if err != nil {
		return fmt.Errorf("cloudruevolution: create record: %w", err)
	}

	d.recordIDsMu.Lock()
	d.recordIDs[token] = operation.ResourceID
	d.recordIDsMu.Unlock()

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	d.recordIDsMu.Lock()
	recordID, ok := d.recordIDs[token]
	d.recordIDsMu.Unlock()

	if !ok {
		return fmt.Errorf("cloudruevolution: unknown record ID for '%s' '%s'", info.EffectiveFQDN, token)
	}

	operation, err := d.client.DeletePublicRecord(ctx, recordID)
	if err != nil {
		return fmt.Errorf("cloudruevolution: delete record: %w", err)
	}

	_, err = d.waitOperation(ctx, operation)
	if err != nil {
		return fmt.Errorf("cloudruevolution: delete record: %w", err)
	}

	d.recordIDsMu.Lock()
	delete(d.recordIDs, token)
	d.recordIDsMu.Unlock()

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) findZone(ctx context.Context, authZone string) (*internal.PublicZone, error) {
	zone := dns01.UnFqdn(authZone)

	var pageToken string

	for {
		page, err := d.client.GetPublicZones(ctx, d.config.ProjectID, pageToken)
		if err != nil {
			return nil, err
		}

		for _, z := range page.Zones {
			if strings.EqualFold(dns01.UnFqdn(z.Domain), zone) {
				return &z, nil
			}
		}

		if page.NextPageToken == "" {
			break
		}

		pageToken = page.NextPageToken
	}

	return nil, fmt.Errorf("zone %s not found (project: %s)", zone, d.config.ProjectID)
}

func (d *DNSProvider) waitOperation(ctx context.Context, op *internal.Operation) (*internal.Operation, error) {
	if op.Done {
		return op, operationError(op)
	}

	err := wait.Retry(ctx,
		func() error {
			var err error

			op, err = d.client.GetOperation(ctx, op.ID)
			if err != nil {
				return backoff.Permanent(err)
			}

			if !op.Done {
				return fmt.Errorf("operation %s not done", op.ID)
			}

			return nil
		},
		backoff.WithBackOff(backoff.NewConstantBackOff(d.config.PollingInterval)),
		backoff.WithMaxElapsedTime(d.config.PropagationTimeout),
	)
	if err != nil {
		return nil, err
	}

	return op, operationError(op)
}

func operationError(op *internal.Operation) error {
	if op.Error == nil {
		return nil
	}

	return fmt.Errorf("operation %s failed: %w", op.ID, op.Error)
}
