package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// StripTrailingSlash removes trailing slashes from request path before routing
// This prevents CORS issues from redirects while keeping routes clean
func StripTrailingSlash() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Strip trailing slash if present (except for root "/")
		if len(path) > 1 && strings.HasSuffix(path, "/") {
			c.Request.URL.Path = strings.TrimSuffix(path, "/")
		}

		c.Next()
	}
}
