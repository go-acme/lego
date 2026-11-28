// Package dreamhostv1 implements a DNS provider for solving the DNS-01 challenge using DreamHost v1.
package dreamhostv1

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/internal/wait"
	"github.com/go-acme/lego/v5/platform/env"
	"github.com/go-acme/lego/v5/providers/dns/dreamhostv1/internal"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
)

// Environment variables names.
const (
	envNamespace = "DREAMHOSTV1_"

	EnvAPIKey = envNamespace + "API_KEY"

	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	APIKey string

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	HTTPClient         *http.Client
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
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
}

// NewDNSProvider returns a DNSProvider instance configured for DreamHost.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvAPIKey)
	if err != nil {
		return nil, fmt.Errorf("dreamhostv1: %w", err)
	}

	config := NewDefaultConfig()
	config.APIKey = values[EnvAPIKey]

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for DreamHost.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("dreamhostv1: the configuration of the DNS provider is nil")
	}

	client, err := internal.NewClient(config.APIKey)
	if err != nil {
		return nil, fmt.Errorf("dreamhostv1: %w", err)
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
		return fmt.Errorf("dreamhostv1: could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("dreamhostv1: %w", err)
	}

	request := internal.CreateRecordRequest{
		Records: []internal.DNSRecordInput{{
			Name: subDomain,
			Type: "TXT",
			Fields: internal.Fields{
				Content: info.Value,
			},
		}},
	}

	reqStatus, err := d.client.CreateRecord(ctx, dns01.UnFqdn(authZone), request)
	if err != nil {
		return fmt.Errorf("dreamhostv1: create record: %w", err)
	}

	err = d.waitTask(ctx, reqStatus.TaskID)
	if err != nil {
		return fmt.Errorf("dreamhostv1: %w", err)
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("dreamhostv1: could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("dreamhostv1: %w", err)
	}

	request := internal.DeleteRecordRequest{
		Record: internal.DNSRecordCriteria{
			Name:  subDomain,
			Type:  "TXT",
			Value: info.Value,
		},
	}

	reqStatus, err := d.client.DeleteRecord(ctx, dns01.UnFqdn(authZone), request)
	if err != nil {
		return fmt.Errorf("dreamhostv1: delete record: %w", err)
	}

	err = d.waitTask(ctx, reqStatus.TaskID)
	if err != nil {
		return fmt.Errorf("dreamhostv1: %w", err)
	}

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) waitTask(ctx context.Context, taskID string) error {
	return wait.Retry(ctx,
		func() error {
			task, err := d.client.GetTaskStatus(ctx, taskID)
			if err != nil {
				return backoff.Permanent(fmt.Errorf("get task status: %w", err))
			}

			switch task.Status {
			case internal.StatusScheduled:
				return fmt.Errorf("task status: %s", task.Status)
			case internal.StatusSuccess:
				return nil
			default:
				return backoff.Permanent(fmt.Errorf("task status: %s", task.Status))
			}
		},
		backoff.WithBackOff(backoff.NewConstantBackOff(d.config.PollingInterval)),
		backoff.WithMaxElapsedTime(d.config.PropagationTimeout),
		backoff.WithNotify(wait.SimpleNotify("dreamhostv1: waiting for the success task status")),
	)
}
