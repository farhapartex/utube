package httpserver

import "github.com/gin-gonic/gin"

// Response is the envelope of every successful API response: {"data": ...}.
type Response[T any] struct {
	Data T `json:"data"`
}

// MessageData is the payload for responses that only confirm an action.
type MessageData struct {
	Message string `json:"message" example:"Your account is created, check your email to activate it"`
}

// ErrorResponse is the error body returned by every API.
type ErrorResponse struct {
	Error string `json:"error" example:"something went wrong"`
}

// Respond writes data wrapped in the standard envelope, so handlers never build it by hand.
func Respond[T any](c *gin.Context, status int, data T) {
	c.JSON(status, Response[T]{Data: data})
}

func RespondError(c *gin.Context, status int, message string) {
	c.JSON(status, ErrorResponse{Error: message})
}
