package middleware

import (
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// Compression enables gzip compression for responses
func Compression() gin.HandlerFunc {
	return gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedPaths([]string{
		"/metrics",  // Don't compress metrics
		"/health",   // Don't compress health checks
		"/ready",    // Don't compress readiness checks
	}))
}
