package internal

type APIResponse[T any] struct {
	Timestamp int64 `json:"ts"`
	Result    T     `json:"result"`
}

type ErrorResult struct {
	Error *APIError `json:"error"`
}

type APIError struct {
	Message string `json:"message"`
}

func (a *APIError) Error() string {
	return a.Message
}

type Auth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Token struct {
	Token        string   `json:"token"`
	ExpiresAt    string   `json:"expires_at"`
	UserID       string   `json:"u_id"`
	Username     string   `json:"u_name"`
	PrimaryEmail string   `json:"u_primary_email"`
	Grants       []string `json:"s_grants"`
}

type Record struct {
	Hash string `json:"hash,omitempty"`
	Type string `json:"type,omitempty"`
	Host string `json:"host,omitempty"`
	Text string `json:"text,omitempty"`
	TTL  int    `json:"ttl,omitempty"`
}

type RecordsResult struct {
	Records []Record `json:"records"`
}

type CreateRecordResult struct {
	Hash []string `json:"hash"`
}

type DeleteRecordResult struct {
	Deleted int `json:"deleted"`
}
