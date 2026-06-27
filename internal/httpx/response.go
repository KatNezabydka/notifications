// Package httpx provides the shared response envelope used by every JSON
// endpoint, so the API always answers in one of two shapes:
//
//	{ "status": "ok",    "data": { ... } }
//	{ "status": "error", "errorMessage": "...", "data": {} }
package httpx

import "github.com/gin-gonic/gin"

const (
	statusOK    = "ok"
	statusError = "error"
)

// Envelope is the single response shape for all JSON endpoints.
type Envelope struct {
	Status       string `json:"status"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	Data         any    `json:"data"`
}

// Pagination is the standard paging block embedded in list responses' data.
type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// OK writes a success envelope. A nil data is rendered as an empty object so
// the `data` field is always present.
func OK(c *gin.Context, code int, data any) {
	c.JSON(code, Envelope{Status: statusOK, Data: orEmpty(data)})
}

// Error writes an error envelope and stops the handler chain.
func Error(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, Envelope{Status: statusError, ErrorMessage: message, Data: emptyObject()})
}

func orEmpty(data any) any {
	if data == nil {
		return emptyObject()
	}
	return data
}

func emptyObject() any { return struct{}{} }
