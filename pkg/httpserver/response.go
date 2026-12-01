package httpserver

// ErrorResponse is the error body returned by every API.
type ErrorResponse struct {
	Error string `json:"error" example:"something went wrong"`
}
