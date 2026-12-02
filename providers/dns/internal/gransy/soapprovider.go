package gransy

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"github.com/go-acme/lego/v5/providers/dns/internal/gransy/internal/soap"
)

var _ challenge.ProviderTimeout = (*SOAPProvider)(nil)

type SOAPProvider struct {
	config *Config
	client *soap.Client

	recordIDs   map[string]string
	recordIDsMu sync.Mutex
}

func newSOAPProviderConfig(config *Config, baseURL string) (*SOAPProvider, error) {
	if config == nil {
		return nil, errors.New("the configuration of the DNS provider is nil")
	}

	client, err := soap.NewClient(baseURL, config.Login, config.Password)
	if err != nil {
		return nil, err
	}

	if config.HTTPClient != nil {
		client.HTTPClient = config.HTTPClient
	}

	client.HTTPClient = clientdebug.Wrap(client.HTTPClient)

	return &SOAPProvider{
		config:    config,
		client:    client,
		recordIDs: make(map[string]string),
	}, nil
}

// Present creates a TXT record to fulfill the dns-01 challenge.
func (d *SOAPProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return err
	}

	ctxAuth, err := d.client.CreateAuthenticatedContext(ctx)
	if err != nil {
		return err
	}

	record := soap.Record{
		Name:    subDomain,
		Type:    "TXT",
		Content: info.Value,
		TTL:     d.config.TTL,
	}

	recordID, err := d.client.AddDNSRecord(ctxAuth, dns01.UnFqdn(authZone), record)
	if err != nil {
		return fmt.Errorf("add DNS record: %w", err)
	}

	d.recordIDsMu.Lock()
	d.recordIDs[token] = recordID
	d.recordIDsMu.Unlock()

	return nil
}

// CleanUp removes the record matching the specified parameters.
func (d *SOAPProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("could not find zone for domain %q: %w", domain, err)
	}

	d.recordIDsMu.Lock()
	recordID, ok := d.recordIDs[token]
	d.recordIDsMu.Unlock()

	if !ok {
		return fmt.Errorf("unknown record ID for '%s'", info.EffectiveFQDN)
	}

	ctxAuth, err := d.client.CreateAuthenticatedContext(ctx)
	if err != nil {
		return err
	}

	err = d.client.DeleteDNSRecord(ctxAuth, dns01.UnFqdn(authZone), recordID)
	if err != nil {
		return fmt.Errorf("delete record: %w", err)
	}

	d.recordIDsMu.Lock()
	delete(d.recordIDs, token)
	d.recordIDsMu.Unlock()

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *SOAPProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}
