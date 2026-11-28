package internal

import (
	"context"
)

// GetSyncProgress gets sync progress of all CloudDNS NS servers.
func (c *Client) GetSyncProgress(ctx context.Context, zoneName string) (*SyncProgress, error) {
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
