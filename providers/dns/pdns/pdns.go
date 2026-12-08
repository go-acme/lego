package pdns

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/log"
	"github.com/go-acme/lego/v5/platform/env"
)

// Environment variables names.
const (
	envNamespace = "PDNS_"

	EnvAPIURL = envNamespace + "API_URL"
	EnvAPIKey = envNamespace + "API_KEY"

	EnvServerName = envNamespace + "SERVER_NAME"
	EnvAPIVersion = envNamespace + "API_VERSION"

	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// DNSProvider implements the challenge.Provider interface.
type DNSProvider struct {
	config    *multiConfig
	providers map[string]challenge.ProviderTimeout
}

// NewDNSProvider returns a DNSProvider instance configured for pdns.
// Credentials must be passed in the environment variables.
func NewDNSProvider() (*DNSProvider, error) {
	mapping, err := parseEnvMapping(os.Environ())
	if err != nil {
		return nil, fmt.Errorf("pdns: %w", err)
	}

	if len(mapping) == 0 {
		mapping[""] = &envNames{
			host:    EnvAPIURL,
			key:     EnvAPIKey,
			server:  EnvServerName,
			version: EnvAPIVersion,
		}
	} else if env.GetOrFile(EnvAPIURL) != "" {
		log.Warnf(log.LazySprintf("The env var %s is ignored when using Multiple Main Nodes syntax.", EnvAPIURL))
	}

	config := newDefaultMultiConfig()

	for k, v := range mapping {
		values, err := env.Get(v.Host(), v.Key())
		if err != nil {
			return nil, fmt.Errorf("pdns%s: %w", scope(k), err)
		}

		hostURL, err := url.Parse(values[v.Host()])
		if err != nil {
			return nil, fmt.Errorf("pdns%s: %w", scope(k), err)
		}

		sConfig := newDefaultServerConfig()
		sConfig.Host = hostURL
		sConfig.APIKey = values[v.Key()]
		sConfig.ServerName = env.GetOrDefaultString(v.Server(), "localhost")
		sConfig.APIVersion = env.GetOrDefaultInt(v.Version(), 0)

		config.ServerConfigs[k] = sConfig
	}

	return newDNSProviderMultiConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for pdns.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	m := &DNSProvider{
		providers: make(map[string]challenge.ProviderTimeout),
	}

	provider, err := newInternalDNSProviderConfig(config)
	if err != nil {
		return nil, fmt.Errorf("pdns: %w", err)
	}

	m.providers[""] = provider

	m.config = &multiConfig{
		ServerConfigs: map[string]*serverConfig{"": {
			Host:       config.Host,
			APIKey:     config.APIKey,
			ServerName: config.ServerName,
			APIVersion: config.APIVersion,
			HTTPClient: config.HTTPClient,
		}},

		PropagationTimeout: config.PropagationTimeout,
		PollingInterval:    config.PollingInterval,
		TTL:                config.TTL,
	}

	return m, nil
}

func newDNSProviderMultiConfig(config *multiConfig) (*DNSProvider, error) {
	m := &DNSProvider{
		providers: make(map[string]challenge.ProviderTimeout),
		config:    config,
	}

	for k, sConfig := range config.ServerConfigs {
		cfg := NewDefaultConfig()

		cfg.TTL = config.TTL
		cfg.PropagationTimeout = config.PropagationTimeout
		cfg.PollingInterval = config.PollingInterval

		cfg.Host = sConfig.Host
		cfg.APIKey = sConfig.APIKey
		cfg.ServerName = sConfig.ServerName
		cfg.APIVersion = sConfig.APIVersion
		cfg.HTTPClient = sConfig.HTTPClient

		provider, err := newInternalDNSProviderConfig(cfg)
		if err != nil {
			return nil, fmt.Errorf("pdns%s: %w", scope(k), err)
		}

		m.providers[k] = provider
	}

	return m, nil
}

// Present creates a TXT record to fulfill the dns-01 challenge.
func (d *DNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	for id, provider := range d.providers {
		err := provider.Present(ctx, domain, token, keyAuth)
		if err != nil {
			return fmt.Errorf("pdns%s: %w", scope(id), err)
		}
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	var err error

	for id, provider := range d.providers {
		errC := provider.CleanUp(ctx, domain, token, keyAuth)
		if errC != nil {
			err = errors.Join(err, fmt.Errorf("pdns%s: %w", scope(id), errC))
		}
	}

	return err
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func scope(id string) string {
	if id != "" {
		return "[" + id + "]"
	}

	return id
}
