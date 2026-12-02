package internal

import (
	"fmt"
)

type ErrorEnvelope struct {
	APIError *APIError `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%s: %s", a.Code, a.Message)
}

type APIResponse[D any] struct {
	Data D         `json:"data"`
	Meta *Metadata `json:"meta"`
}

type Domain struct {
	ID               string `json:"id"`
	SLD              string `json:"sld"`
	TLD              string `json:"tld"`
	Fqdn             string `json:"fqdn"`
	State            string `json:"state"`
	SetupState       string `json:"setup-state"`
	Registrar        string `json:"registrar"`
	IsJapaneseDomain bool   `json:"is-japanese-domain"`
}

type Metadata struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page-size"`
}

type DomainsQuery struct {
	Page        int    `url:"page,omitempty"`
	PageSize    int    `url:"page-size,omitempty"`
	FQDN        string `url:"fqdn,omitempty"`
	State       string `url:"state,omitempty"`
	StatusGroup string `url:"status-group,omitempty"`
	Sort        string `url:"sort,omitempty"`
	Query       string `url:"q,omitempty"`
}

type Record struct {
	ID    int64  `json:"id,omitempty"`
	Fqdn  string `json:"fqdn,omitempty"`
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
	TTL   int    `json:"ttl,omitempty"`
}
