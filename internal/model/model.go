package model

type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type ErrorResponse struct {
	Error string `json:"error"`
}
