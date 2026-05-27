package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var isAccessLogEnabled = false

// IsAccessLogEnabled return whether the accesslog was enabled or not
func IsAccessLogEnabled() bool { _ = "STUB: not implemented"; return false }

// isAccessLogEnabled enable the accesslog
func EnableAccessLog() { _ = "STUB: not implemented"; return }

// DisableAccessLog disable the accesslog
func DisableAccessLog() { _ = "STUB: not implemented"; return }

// RequestIDMiddleware set request uuid into context
func RequestIDMiddleware(c *gin.Context) { _ = "STUB: not implemented"; return }

// AccessLogMiddleware generate accesslog and output
func AccessLogMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}

// Start timer

// Process request

// Shutdown timer
