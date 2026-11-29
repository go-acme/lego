// Package noderings implements a DNS provider for solving the DNS-01 challenge using NodeRings.
package noderings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/platform/env"
	"github.com/go-acme/lego/v5/providers/dns/internal/clientdebug"
	"github.com/go-acme/lego/v5/providers/dns/noderings/internal"
)

// Environment variables names.
const (
	envNamespace = "NODERINGS_"

	EnvToken          = envNamespace + "TOKEN"
	EnvOrganizationID = envNamespace + "ORGANIZATION_ID"

	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
	EnvHTTPTimeout        = envNamespace + "HTTP_TIMEOUT"
)

const pageSize = 100

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	Token          string
	OrganizationID string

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

	zoneIDs   map[string]string
	zoneIDsMu sync.Mutex
}

// NewDNSProvider returns a DNSProvider instance configured for NodeRings.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvToken)
	if err != nil {
		return nil, fmt.Errorf("noderings: %w", err)
	}

	config := NewDefaultConfig()
	config.Token = values[EnvToken]
	config.OrganizationID = env.GetOrFile(EnvOrganizationID)

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for NodeRings.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("noderings: the configuration of the DNS provider is nil")
	}

	client, err := internal.NewClient(config.Token, config.OrganizationID)
	if err != nil {
		return nil, fmt.Errorf("noderings: %w", err)
	}

	if config.HTTPClient != nil {
		client.HTTPClient = config.HTTPClient
	}

	client.HTTPClient = clientdebug.Wrap(client.HTTPClient)

	return &DNSProvider{
		config:  config,
		client:  client,
		zoneIDs: make(map[string]string),
	}, nil
}

// Present creates a TXT record using the specified parameters.
func (d *DNSProvider) Present(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("noderings: could not find zone for domain %q: %w", domain, err)
	}

	zone, err := d.findZone(ctx, dns01.UnFqdn(authZone))
	if err != nil {
		return fmt.Errorf("noderings: %w", err)
	}

	subDomain, err := extractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("noderings: %w", err)
	}

	existingRRSet, err := d.findTXTRecord(ctx, zone.ID, subDomain)
	if err != nil {
		return fmt.Errorf("noderings: %w", err)
	}

	value := strconv.Quote(info.Value)

	record := internal.Record{
		Name: subDomain,
		Type: "TXT",
		TTL:  json.Number(strconv.Itoa(d.config.TTL)),
		Data: []string{value},
	}

	if existingRRSet != nil {
		if slices.Contains(existingRRSet.Data, value) {
			return nil
		}

		record.Data = append(record.Data, existingRRSet.Data...)
	}

	_, err = d.client.UpsertRecord(ctx, zone.ID, record)
	if err != nil {
		return fmt.Errorf("noderings: upsert record: %w", err)
	}

	d.zoneIDsMu.Lock()
	d.zoneIDs[token] = zone.ID
	d.zoneIDsMu.Unlock()

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	d.zoneIDsMu.Lock()
	zoneID, ok := d.zoneIDs[token]
	d.zoneIDsMu.Unlock()

	if !ok {
		return fmt.Errorf("noderings: unknown zone ID for '%s' '%s'", info.EffectiveFQDN, token)
	}

	d.zoneIDsMu.Lock()
	delete(d.zoneIDs, token)
	d.zoneIDsMu.Unlock()

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("noderings: could not find zone for domain %q: %w", domain, err)
	}

	subDomain, err := extractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("noderings: %w", err)
	}

	existingRRSet, err := d.findTXTRecord(ctx, zoneID, subDomain)
	if err != nil {
		return fmt.Errorf("noderings: %w", err)
	}

	if existingRRSet == nil {
		return nil
	}

	value := strconv.Quote(info.Value)

	countExisting := len(existingRRSet.Data)

	data := slices.DeleteFunc(existingRRSet.Data, func(v string) bool { return v == value })

	if countExisting == len(data) {
		return nil
	}

	if len(data) == 0 {
		filter := &internal.RecordFilter{
			Name: subDomain,
			Type: "TXT",
		}

		err = d.client.DeleteRecord(ctx, zoneID, filter)
		if err != nil {
			return fmt.Errorf("noderings: delete record: %w", err)
		}

		return nil
	}

	record := internal.Record{
		Name: subDomain,
		Type: "TXT",
		TTL:  existingRRSet.TTL,
		Data: data,
	}

	_, err = d.client.UpsertRecord(ctx, zoneID, record)
	if err != nil {
		return fmt.Errorf("noderings: upsert record: %w", err)
	}

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) findZone(ctx context.Context, authZone string) (*internal.Zone, error) {
	var count int64

	pager := &internal.Pager{Size: pageSize}

	for {
		result, err := d.client.ListZones(ctx, pager)
		if err != nil {
			return nil, fmt.Errorf("list zones: %w", err)
		}

		for _, zone := range result.Zones {
			if strings.EqualFold(dns01.UnFqdn(zone.Name), authZone) {
				return &zone, nil
			}
		}

		count += int64(len(result.Zones))

		total, err := result.TotalCount.Int64()
		if err != nil {
			return nil, err
		}

		if len(result.Zones) == 0 || count >= total {
			return nil, errors.New("no zone found")
		}

		pager.Page++
	}
}

func (d *DNSProvider) findTXTRecord(ctx context.Context, zoneID, name string) (*internal.Record, error) {
	var count int64

	filter := &internal.RecordFilter{
		Name: name,
		Type: "TXT",
	}

	pager := &internal.Pager{Size: pageSize}

	for {
		result, err := d.client.ListRecords(ctx, zoneID, filter, pager)
		if err != nil {
			return nil, fmt.Errorf("list records: %w", err)
		}

		for _, record := range result.Records {
			if strings.EqualFold(dns01.UnFqdn(record.Name), name) && strings.EqualFold(record.Type, "TXT") {
				return &record, nil
			}
		}

		count += int64(len(result.Records))

		total, err := result.TotalCount.Int64()
		if err != nil {
			return nil, err
		}

		if len(result.Records) == 0 || count >= total {
			return nil, nil
		}

		pager.Page++
	}
}

func extractSubDomain(fqdn, authZone string) (string, error) {
	if dns01.UnFqdn(fqdn) == authZone {
		return "@", nil
	}

	return dns01.ExtractSubDomain(fqdn, authZone)
}
