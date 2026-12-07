// Package pdns implements a DNS provider for solving the DNS-01 challenge using PowerDNS nameserver.
package pdns

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/log"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"github.com/go-acme/lego/v5/providers/dns/pdns/internal"
)

var _ challenge.ProviderTimeout = (*internalDNSProvider)(nil)

// internalDNSProvider implements the challenge.Provider interface.
type internalDNSProvider struct {
	config *Config
	client *internal.Client
}

// newInternalDNSProviderConfig return a internalDNSProvider instance configured for pdns.
func newInternalDNSProviderConfig(config *Config) (*internalDNSProvider, error) {
	if config == nil {
		return nil, errors.New("the configuration of the DNS provider is nil")
	}

	if config.APIKey == "" {
		return nil, errors.New("API key missing")
	}

	if config.Host == nil || config.Host.Host == "" {
		return nil, errors.New("API URL missing")
	}

	client := internal.NewClient(config.Host, config.ServerName, config.APIVersion, config.APIKey)

	if config.HTTPClient != nil {
		client.HTTPClient = config.HTTPClient
	}

	client.HTTPClient = clientdebug.Wrap(client.HTTPClient)

	if config.APIVersion <= 0 {
		err := client.SetAPIVersion(context.Background())
		if err != nil {
			log.Warn("failed to get API version.", log.ErrorAttr(err))
		}
	}

	return &internalDNSProvider{config: config, client: client}, nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *internalDNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

// Present creates a TXT record to fulfill the dns-01 challenge.
func (d *internalDNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("could not find zone for domain %q: %w", domain, err)
	}

	zone, err := d.client.GetHostedZone(ctx, authZone)
	if err != nil {
		return fmt.Errorf("get hosted zone for %s: %w", authZone, err)
	}

	name := info.EffectiveFQDN
	if d.client.APIVersion() == 0 {
		// pre-v1 API wants non-fqdn
		name = dns01.UnFqdn(info.EffectiveFQDN)
	}

	// Look for existing records.
	existingRRSet := findTxtRecord(zone, info.EffectiveFQDN)

	var records []internal.Record
	if existingRRSet != nil {
		records = existingRRSet.Records
	}

	records = append(records, internal.Record{
		Content:  strconv.Quote(info.Value),
		Disabled: false,

		// pre-v1 API
		Type: "TXT",
		Name: name,
		TTL:  d.config.TTL,
	})

	rrSets := internal.RRSets{
		RRSets: []internal.RRSet{{
			Name:       name,
			ChangeType: "REPLACE",
			Type:       "TXT",
			Kind:       "Master",
			TTL:        d.config.TTL,
			Records:    records,
		}},
	}

	err = d.client.UpdateRecords(ctx, zone, rrSets)
	if err != nil {
		return fmt.Errorf("update records: %w", err)
	}

	err = d.client.Notify(ctx, zone)
	if err != nil {
		return fmt.Errorf("notify: %w", err)
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *internalDNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("could not find zone for domain %q: %w", domain, err)
	}

	zone, err := d.client.GetHostedZone(ctx, authZone)
	if err != nil {
		return fmt.Errorf("get hosted zone for %s: %w", authZone, err)
	}

	// Look for existing records.
	set := findTxtRecord(zone, info.EffectiveFQDN)
	if set == nil {
		return fmt.Errorf("no existing record found for %s", info.EffectiveFQDN)
	}

	var records []internal.Record

	for _, r := range set.Records {
		if r.Content != strconv.Quote(info.Value) {
			records = append(records, r)
		}
	}

	rrSet := internal.RRSet{
		Name: set.Name,
		Type: set.Type,
	}

	if len(records) > 0 {
		rrSet.ChangeType = "REPLACE"
		rrSet.TTL = d.config.TTL
		rrSet.Records = records
	} else {
		rrSet.ChangeType = "DELETE"
	}

	err = d.client.UpdateRecords(ctx, zone, internal.RRSets{RRSets: []internal.RRSet{rrSet}})
	if err != nil {
		return fmt.Errorf("update records: %w", err)
	}

	err = d.client.Notify(ctx, zone)
	if err != nil {
		return fmt.Errorf("notify: %w", err)
	}

	return nil
}

func findTxtRecord(zone *internal.HostedZone, fqdn string) *internal.RRSet {
	for _, set := range zone.RRSets {
		if set.Type == "TXT" && (set.Name == dns01.UnFqdn(fqdn) || set.Name == fqdn) {
			return &set
		}
	}

	return nil
}
