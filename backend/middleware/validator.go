package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequestValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Validate Content-Type for POST/PUT requests
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			ct := c.GetHeader("Content-Type")
			if ct != "" && !strings.Contains(ct, "application/json") && !strings.Contains(ct, "multipart/form-data") {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"error": "不支持的 Content-Type",
				})
				return
			}
		}

		// Limit request body size to 10MB
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)

		c.Next()
	}
}
