package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// WriteError writes a standardized OpenAPI ErrorEnvelope JSON response.
func WriteError(c *gin.Context, status int, code, message string, field *string) {
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Field:   field,
		},
	})
}

// WriteUnauthorized writes a 401 ErrorEnvelope.
func WriteUnauthorized(c *gin.Context, message string) {
	WriteError(c, http.StatusUnauthorized, "unauthorized", message, nil)
}

// WriteForbidden writes a 403 ErrorEnvelope.
func WriteForbidden(c *gin.Context, message string) {
	WriteError(c, http.StatusForbidden, "forbidden", message, nil)
}
