package internal

import (
	"context"
	"fmt"
)

// GetZone Get domain name information for a FQDN.
func (c *Client) GetZone(ctx context.Context, zoneName string) (*Zone, error) {
	zone, err := c.getZone(ctx, zoneName)
	if err != nil {
		return nil, err
	}

	if zone.Name == zoneName {
		return zone, nil
	}

	return nil, fmt.Errorf("zone %s not found", zoneName)
}

// GetUpdateStatus gets sync progress of all CloudDNS NS servers.
func (c *Client) GetUpdateStatus(ctx context.Context, zoneName string) (*SyncProgress, error) {
	statuses, err := c.listUpdateStatus(ctx, zoneName)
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
