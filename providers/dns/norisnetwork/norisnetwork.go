// Package norisnetwork implements a DNS provider for solving the DNS-01 challenge using Noris Network.
package norisnetwork

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/platform/env"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"github.com/go-acme/lego/v5/providers/dns/norisnetwork/internal"
)

// Environment variables names.
const (
	envNamespace = "NORISNETWORK_"

	EnvAPIToken = envNamespace + "API_TOKEN"

	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	APIToken string

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
	HTTPClient         *http.Client
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
		TTL:                env.GetOrDefaultInt(EnvTTL, dns01.DefaultTTL),
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, dns01.DefaultPropagationTimeout),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, dns01.DefaultPollingInterval),
		HTTPClient: &http.Client{
			Timeout: env.GetOrDefaultSecond(EnvHTTPTimeout, 30*time.Second),
		},
	}
}

// DNSProvider implements the challenge.Provider interface.
type DNSProvider struct {
	config *Config
	client *internal.Client

	zones   map[string]*internal.Zone
	zonesMu sync.Mutex
}

// NewDNSProvider returns a DNSProvider instance configured for Noris Network.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvAPIToken)
	if err != nil {
		return nil, fmt.Errorf("norisnetwork: %w", err)
	}

	config := NewDefaultConfig()
	config.APIToken = values[EnvAPIToken]

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for Noris Network.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("norisnetwork: the configuration of the DNS provider is nil")
	}

	client, err := internal.NewClient(config.APIToken)
	if err != nil {
		return nil, fmt.Errorf("norisnetwork: %w", err)
	}

	if config.HTTPClient != nil {
		client.HTTPClient = config.HTTPClient
	}

	client.HTTPClient = clientdebug.Wrap(client.HTTPClient)

	return &DNSProvider{
		config: config,
		client: client,
		zones:  make(map[string]*internal.Zone),
	}, nil
}

// Present creates a TXT record using the specified parameters.
func (d *DNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	zone, err := d.findZone(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("norisnetwork: %w", err)
	}

	d.zonesMu.Lock()
	d.zones[token] = zone
	d.zonesMu.Unlock()

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, zone.NameIDNA)
	if err != nil {
		return fmt.Errorf("norisnetwork: %w", err)
	}

	record := internal.RecordCreate{
		Name:  subDomain,
		Type:  "TXT",
		TTL:   d.config.TTL,
		RData: strconv.Quote(info.Value),
	}

	err = d.client.CreateRecord(ctx, zone.ID, record)
	if err != nil {
		return fmt.Errorf("norisnetwork: create record: %w", err)
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	d.zonesMu.Lock()
	zone, ok := d.zones[token]
	d.zonesMu.Unlock()

	if !ok {
		return fmt.Errorf("norisnetwork: unknown zone  for '%s' '%s'", info.EffectiveFQDN, token)
	}

	d.zonesMu.Lock()
	delete(d.zones, token)
	d.zonesMu.Unlock()

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, zone.NameIDNA)
	if err != nil {
		return fmt.Errorf("norisnetwork: %w", err)
	}

	records, err := d.client.GetRecords(ctx, zone.ID)
	if err != nil {
		return fmt.Errorf("norisnetwork: get records: %w", err)
	}

	value := strconv.Quote(info.Value)

	for _, record := range records {
		if record.NamePrefix != subDomain || record.Type.Title != "TXT" || record.RData != value {
			continue
		}

		err = d.client.DeleteRecord(ctx, zone.ID, record.ID)
		if err != nil {
			return fmt.Errorf("norisnetwork: delete record: %w", err)
		}

		return nil
	}

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) findZone(ctx context.Context, fqdn string) (*internal.Zone, error) {
	zone, err := d.client.FindZone(ctx, dns01.UnFqdn(fqdn))
	if err != nil {
		return nil, fmt.Errorf("find zone for %q: %w", fqdn, err)
	}

	if zone == nil {
		return nil, fmt.Errorf("could not find zone for %q", fqdn)
	}

	return zone, nil
}
