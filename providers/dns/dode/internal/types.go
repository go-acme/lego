package internal

type apiResponse struct {
	Domain  string `json:"domain"`
	Success bool   `json:"success"`
	Error   string `json:"error"`
}
