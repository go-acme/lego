// Package yandexcloud implements a DNS provider for solving the DNS-01 challenge using Yandex Cloud.
package yandexcloud

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/platform/env"
	ycdnsproto "github.com/yandex-cloud/go-genproto/yandex/cloud/dns/v1"
	ycdns "github.com/yandex-cloud/go-sdk/services/dns/v1"
	ycsdk "github.com/yandex-cloud/go-sdk/v2"
	"github.com/yandex-cloud/go-sdk/v2/credentials"
	"github.com/yandex-cloud/go-sdk/v2/pkg/iamkey"
	"github.com/yandex-cloud/go-sdk/v2/pkg/options"
)

// Environment variables names.
const (
	envNamespace = "YANDEX_CLOUD_"

	EnvIamToken = envNamespace + "IAM_TOKEN"
	EnvFolderID = envNamespace + "FOLDER_ID"

	EnvTTL                = envNamespace + "TTL"
	EnvPropagationTimeout = envNamespace + "PROPAGATION_TIMEOUT"
	EnvPollingInterval    = envNamespace + "POLLING_INTERVAL"
)

var _ challenge.ProviderTimeout = (*DNSProvider)(nil)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	IamToken string
	FolderID string

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
		TTL:                env.GetOrDefaultInt(EnvTTL, 60),
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, dns01.DefaultPropagationTimeout),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, dns01.DefaultPollingInterval),
	}
}

// DNSProvider implements the challenge.Provider interface.
type DNSProvider struct {
	lazyClient func() (ycdns.DnsZoneClient, error)

	config *Config
}

// NewDNSProvider returns a DNSProvider instance configured for Yandex Cloud.
func NewDNSProvider() (*DNSProvider, error) {
	values, err := env.Get(EnvIamToken, EnvFolderID)
	if err != nil {
		return nil, fmt.Errorf("yandexcloud: %w", err)
	}

	config := NewDefaultConfig()
	config.IamToken = values[EnvIamToken]
	config.FolderID = values[EnvFolderID]

	return NewDNSProviderConfig(config)
}

// NewDNSProviderConfig return a DNSProvider instance configured for Yandex Cloud.
func NewDNSProviderConfig(config *Config) (*DNSProvider, error) {
	if config == nil {
		return nil, errors.New("yandexcloud: the configuration of the DNS provider is nil")
	}

	if config.IamToken == "" {
		return nil, errors.New("yandexcloud: some credentials information are missing IAM token")
	}

	if config.FolderID == "" {
		return nil, errors.New("yandexcloud: some credentials information are missing folder id")
	}

	key, err := decodeKey(config.IamToken)
	if err != nil {
		return nil, fmt.Errorf("yandexcloud: iam token is malformed: %w", err)
	}

	return &DNSProvider{
		config: config,
		lazyClient: sync.OnceValues(func() (ycdns.DnsZoneClient, error) {
			accountKey, errC := credentials.ServiceAccountKey(key)
			if errC != nil {
				return nil, errC
			}

			sdk, errC := ycsdk.Build(context.Background(), options.WithCredentials(accountKey))
			if errC != nil {
				return nil, errC
			}

			return ycdns.NewDnsZoneClient(sdk), nil
		}),
	}, nil
}

// Present creates a TXT record to fulfill the dns-01 challenge.
func (d *DNSProvider) Present(ctx context.Context, domain, _, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("yandexcloud: could not find zone for domain %q: %w", domain, err)
	}

	client, err := d.lazyClient()
	if err != nil {
		return fmt.Errorf("yandexcloud: unable to build sdk: %w", err)
	}

	zone, err := d.findZone(ctx, client, authZone)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	err = d.upsertRecordSetData(ctx, client, zone.GetId(), subDomain, info.Value)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	return nil
}

// CleanUp removes the TXT record matching the specified parameters.
func (d *DNSProvider) CleanUp(ctx context.Context, domain, _, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, info.EffectiveFQDN)
	if err != nil {
		return fmt.Errorf("yandexcloud: could not find zone for domain %q: %w", domain, err)
	}

	client, err := d.lazyClient()
	if err != nil {
		return fmt.Errorf("yandexcloud: unable to build sdk: %w", err)
	}

	zone, err := d.findZone(ctx, client, authZone)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	subDomain, err := dns01.ExtractSubDomain(info.EffectiveFQDN, authZone)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	err = d.removeRecordSetData(ctx, client, zone.GetId(), subDomain, info.Value)
	if err != nil {
		return fmt.Errorf("yandexcloud: %w", err)
	}

	return nil
}

// Timeout returns the timeout and interval to use when checking for DNS propagation.
// Adjusting here to cope with spikes in propagation times.
func (d *DNSProvider) Timeout() (timeout, interval time.Duration) {
	return d.config.PropagationTimeout, d.config.PollingInterval
}

func (d *DNSProvider) findZone(ctx context.Context, client ycdns.DnsZoneClient, authZone string) (*ycdnsproto.DnsZone, error) {
	list := &ycdnsproto.ListDnsZonesRequest{
		FolderId: d.config.FolderID,
		PageSize: 1000,
	}

	for {
		response, err := client.List(ctx, list)
		if err != nil {
			return nil, fmt.Errorf("list zones: %w", err)
		}

		for _, zone := range response.GetDnsZones() {
			if zone.GetZone() == authZone {
				return zone, nil
			}
		}

		if response.GetNextPageToken() == "" {
			break
		}

		list.PageToken = response.GetNextPageToken()
	}

	return nil, fmt.Errorf("zone not found for %s", authZone)
}

func (d *DNSProvider) upsertRecordSetData(ctx context.Context, client ycdns.DnsZoneClient, zoneID, name, value string) error {
	get := &ycdnsproto.GetDnsZoneRecordSetRequest{
		DnsZoneId: zoneID,
		Name:      name,
		Type:      "TXT",
	}

	exist, err := client.GetRecordSet(ctx, get)
	if err != nil {
		if !strings.Contains(err.Error(), "RecordSet not found") {
			return err
		}
	}

	record := &ycdnsproto.RecordSet{
		Name: name,
		Type: "TXT",
		Ttl:  int64(d.config.TTL),
		Data: []string{},
	}

	var deletions []*ycdnsproto.RecordSet

	if exist != nil {
		record.SetData(append(record.GetData(), exist.GetData()...))
		deletions = append(deletions, exist)
	}

	appended := appendRecordSetData(record, value)
	if !appended {
		// The value already present in RecordSet, nothing to do
		return nil
	}

	update := &ycdnsproto.UpdateRecordSetsRequest{
		DnsZoneId: zoneID,
		Deletions: deletions,
		Additions: []*ycdnsproto.RecordSet{record},
	}

	_, err = client.UpdateRecordSets(ctx, update)

	return err
}

func (d *DNSProvider) removeRecordSetData(ctx context.Context, client ycdns.DnsZoneClient, zoneID, name, value string) error {
	get := &ycdnsproto.GetDnsZoneRecordSetRequest{
		DnsZoneId: zoneID,
		Name:      name,
		Type:      "TXT",
	}

	previousRecord, err := client.GetRecordSet(ctx, get)
	if err != nil {
		if strings.Contains(err.Error(), "RecordSet not found") {
			// RecordSet is not present, nothing to do
			return nil
		}

		return err
	}

	var additions []*ycdnsproto.RecordSet

	if len(previousRecord.GetData()) > 1 {
		// RecordSet is not empty we should update it
		record := &ycdnsproto.RecordSet{
			Name: name,
			Type: "TXT",
			Ttl:  int64(d.config.TTL),
			Data: []string{},
		}

		for _, data := range previousRecord.GetData() {
			if data != value {
				record.SetData(append(record.GetData(), data))
			}
		}

		additions = append(additions, record)
	}

	update := &ycdnsproto.UpdateRecordSetsRequest{
		DnsZoneId: zoneID,
		Deletions: []*ycdnsproto.RecordSet{previousRecord},
		Additions: additions,
	}

	_, err = client.UpdateRecordSets(ctx, update)

	return err
}

// decodeKey converts base64 encoded json of iam token to struct.
func decodeKey(accountB64 string) (*iamkey.Key, error) {
	account, err := base64.StdEncoding.DecodeString(accountB64)
	if err != nil {
		return nil, err
	}

	key := &iamkey.Key{}

	err = json.Unmarshal(account, key)
	if err != nil {
		return nil, err
	}

	return key, nil
}

func appendRecordSetData(record *ycdnsproto.RecordSet, value string) bool {
	if slices.Contains(record.GetData(), value) {
		return false
	}

	record.SetData(append(record.GetData(), value))

	return true
}
