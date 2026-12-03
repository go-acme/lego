package internal

import (
	"fmt"
	"time"
)

type APIError struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%d: %s", a.Code, a.Message)
}

type AuthRequest struct {
	KeyID  string `json:"keyId"`
	Secret string `json:"secret"`
}

type Operation struct {
	ID          string    `json:"id,omitempty"`
	ResourceID  string    `json:"resourceId,omitempty"`
	CreatedAt   time.Time `json:"createdAt,omitzero"`
	UpdatedAt   time.Time `json:"updatedAt,omitzero"`
	Done        bool      `json:"done,omitempty"`
	Description string    `json:"description,omitempty"`
	Error       *APIError `json:"error,omitempty"`
}

type PublicZonesResponse struct {
	Zones         []PublicZone `json:"zones"`
	NextPageToken string       `json:"nextPageToken"`
}

type PublicZone struct {
	ID        string    `json:"id,omitempty"`
	CreateAt  time.Time `json:"createAt,omitzero"`
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	ProjectID string    `json:"projectId,omitempty"`
	Name      string    `json:"name,omitempty"`
	Domain    string    `json:"domain,omitempty"`
	State     string    `json:"state,omitempty"`
}

type PublicRecord struct {
	ID           string    `json:"id,omitempty"`
	PublicZoneID string    `json:"publicZoneId,omitempty"`
	CreateAt     time.Time `json:"createAt,omitzero"`
	UpdatedAt    time.Time `json:"updatedAt,omitzero"`
	Name         string    `json:"name,omitempty"`
	Type         string    `json:"type,omitempty"`
	Values       []string  `json:"values,omitempty"`
	TTL          int       `json:"ttl,omitempty"`
	Description  string    `json:"description,omitempty"`
}
