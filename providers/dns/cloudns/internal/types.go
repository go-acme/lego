package internal

type apiResponse struct {
	Status            string `json:"status"`
	StatusDescription string `json:"statusDescription"`
}

// Zone is a zone.
type Zone struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Record is a record.
type Record struct {
	ID     int    `json:"id,string"`
	Type   string `json:"type"`
	Host   string `json:"host"`
	Record string `json:"record"`
	TTL    int    `json:"ttl,string"`
	Status int    `json:"status"`
}

// UpdateStatus is a server Sync status.
type UpdateStatus struct {
	Server  string `json:"server"`
	IP4     string `json:"ip4"`
	IP6     string `json:"ip6"`
	Updated bool   `json:"updated"`
}

type SyncProgress struct {
	Complete bool `json:"complete"`
	Updated  int  `json:"updated"`
	Total    int  `json:"total"`
}

type RecordsFilter struct {
	DomainName string `url:"domain-name"`
	Host       string `url:"host"`
	Type       string `url:"type"`
}

type RecordRequest struct {
	DomainName string `url:"domain-name"`
	Host       string `url:"host"`
	Value      string `url:"record"`
	TTL        int    `url:"ttl"`
	Type       string `url:"record-type"`
}
