package model

type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type ErrorResponse struct {
	Error string `json:"error"`
}

type Stats struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}
