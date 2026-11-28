package internal

import (
	"context"
	"fmt"

	"github.com/go-acme/lego/v5/challenge/dns01"
)

// GetZone Get domain name information for a FQDN.
func (c *Client) GetZone(ctx context.Context, authFQDN string) (*Zone, error) {
	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, authFQDN)
	if err != nil {
		return nil, fmt.Errorf("could not find zone: %w", err)
	}

	authZoneName := dns01.UnFqdn(authZone)

	zone, err := c.getZone(ctx, authZoneName)
	if err != nil {
		return nil, err
	}

	if zone.Name == authZoneName {
		return zone, nil
	}

	return nil, fmt.Errorf("zone %s not found for authFQDN %s", authZoneName, authFQDN)
}

// AddTxtRecord adds a TXT record.
// https://www.cloudns.net/wiki/article/58/
func (c *Client) AddTxtRecord(ctx context.Context, zoneName, fqdn, value string, ttl int) error {
	subDomain, err := dns01.ExtractSubDomain(fqdn, zoneName)
	if err != nil {
		return err
	}

	rr := RecordRequest{
		DomainName: zoneName,
		Host:       subDomain,
		Value:      value,
		TTL:        ttlRounder(ttl),
		Type:       "TXT",
	}

	return c.AddRecord(ctx, rr)
}

// FindTxtRecord returns the TXT record a zone ID and a FQDN.
func (c *Client) FindTxtRecord(ctx context.Context, zoneName, fqdn string) (*Record, error) {
	subDomain, err := dns01.ExtractSubDomain(fqdn, zoneName)
	if err != nil {
		return nil, err
	}

	filter := RecordsFilter{
		DomainName: zoneName,
		Host:       subDomain,
		Type:       "TXT",
	}

	raw, err := c.ListRecords(ctx, filter)
	if err != nil {
		return nil, err
	}

	for _, record := range raw {
		if record.Host == subDomain && record.Type == "TXT" {
			return &record, nil
		}
	}

	return nil, nil
}

// ListTxtRecords returns the TXT records a zone ID and a FQDN.
func (c *Client) ListTxtRecords(ctx context.Context, zoneName, fqdn string) ([]Record, error) {
	subDomain, err := dns01.ExtractSubDomain(fqdn, zoneName)
	if err != nil {
		return nil, err
	}

	filter := RecordsFilter{
		DomainName: zoneName,
		Host:       subDomain,
		Type:       "TXT",
	}

	raw, err := c.ListRecords(ctx, filter)
	if err != nil {
		return nil, err
	}

	var records []Record

	for _, record := range raw {
		if record.Host == subDomain && record.Type == "TXT" {
			records = append(records, record)
		}
	}

	return records, nil
}

// GetUpdateStatus gets sync progress of all CloudDNS NS servers.
func (c *Client) GetUpdateStatus(ctx context.Context, zoneName string) (*SyncProgress, error) {
	statuses, err := c.ListUpdateStatus(ctx, zoneName)
	if err != nil {
		return nil, err
	}

	updatedCount := 0

	for _, status := range statuses {
		if status.Updated {
			updatedCount++
		}
	}

	return &SyncProgress{Complete: updatedCount == len(statuses), Updated: updatedCount, Total: len(statuses)}, nil
}
