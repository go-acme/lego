// Package spaceweb implements a DNS provider for solving the DNS-01 challenge using SpaceWeb.
package spaceweb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/platform/env"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"github.com/go-acme/lego/v5/providers/dns/spaceweb/internal"
)

// Environment variables names.
const (
	envNamespace = "SPACEWEB_"

	EnvLogin      = envNamespace + "LOGIN"
	EnvPassword   = envNamespace + "PASSWORD"
	EnvTOTPSecret = envNamespace + "TOTP_SECRET"

	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	Login      string
	Password   string
	TOTPSecret string

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	HTTPClient         *http.Client
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, 10*time.Minute),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, 30*time.Second),
		HTTPClient: &http.Client{
			Timeout: env.GetOrDefaultSecond(EnvHTTPTimeout, 30*time.Second),
		},
	}
}

// DNSProvider implements the challenge.Provider interface.
type DNSProvider struct {
	config *Config
	client *internal.Client
}

// NewDNSProvider returns a DNSProvider instance configured for SpaceWeb.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvLogin, EnvPassword)
	if err != nil {
		return nil, fmt.Errorf("spaceweb: %w", err)
	}

	config := NewDefaultConfig()
	config.Login = values[EnvLogin]
	config.Password = values[EnvPassword]
	config.TOTPSecret = env.GetOrFile(EnvTOTPSecret)

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for SpaceWeb.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("spaceweb: the configuration of the DNS provider is nil")
	}

	client, err := internal.NewClient(config.Login, config.Password, config.TOTPSecret)
	if err != nil {
		return nil, fmt.Errorf("spaceweb: %w", err)
	}

	if config.HTTPClient != nil {
		client.HTTPClient = config.HTTPClient
	}

	client.HTTPClient = clientdebug.Wrap(client.HTTPClient)

	return &DNSProvider{
		config: config,
		client: client,
	}, nil
}

// Present creates a TXT record using the specified parameters.
func (d *DNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("spaceweb: could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("spaceweb: %w", err)
	}

	ctxAuth, err := d.client.CreateAuthenticatedContext(ctx)
	if err != nil {
		return fmt.Errorf("spaceweb: %w", err)
	}

	params := internal.EditTxtParams{
		Domain:    dns01.UnFqdn(authZone),
		Action:    internal.ActionAdd,
		SubDomain: subDomain,
		Value:     info.Value,
	}

	err = d.client.EditTXT(ctxAuth, params)
	if err != nil {
		return fmt.Errorf("spaceweb: add TXT record: %w", err)
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("spaceweb: could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("spaceweb: %w", err)
	}

	ctxAuth, err := d.client.CreateAuthenticatedContext(ctx)
	if err != nil {
		return fmt.Errorf("spaceweb: %w", err)
	}

	zone := dns01.UnFqdn(authZone)

	records, err := d.client.GetRecords(ctxAuth, zone)
	if err != nil {
		return fmt.Errorf("spaceweb: get records: %w", err)
	}

	for _, record := range records {
		if !strings.EqualFold(record.Type, "TXT") || strings.Trim(record.Value, `"`) != info.Value {
			continue
		}

		params := internal.EditTxtParams{
			Domain:    zone,
			Action:    internal.ActionDelete,
			Index:     record.Index,
			SubDomain: subDomain,
			Value:     info.Value,
		}

		err = d.client.EditTXT(ctxAuth, params)
		if err != nil {
			return fmt.Errorf("spaceweb: delete TXT record: %w", err)
		}

		return nil
	}

	return fmt.Errorf("spaceweb: TXT record not found for %q", info.EffectiveFQDN)
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}
