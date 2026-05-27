package handlers

import (
	"regexp"

	"github.com/gin-gonic/gin"
)

func getToken(c *gin.Context) (token string) { _ = "STUB: not implemented"; return "" }

// The user token's format is: [{pool}:]{token}
// there is a optional pool prefix, if provided, use that pool; otherwise use the default pool.
func parseToken(rawToken string) (pool, token string) { _ = "STUB: not implemented"; return "", "" }

func SetupQueueEngine(c *gin.Context) { _ = "STUB: not implemented"; return }

func ValidateToken(c *gin.Context) { _ = "STUB: not implemented"; return }

var paramRegex = regexp.MustCompile("^[-_[:alnum:]]+$")
var multiQueuesRegex = regexp.MustCompile("^[-_,[:alnum:]]+$")

// Validate namespace and queue names don't contain any illegal characters
func ValidateParams(c *gin.Context) { _ = "STUB: not implemented"; return }

func ValidateMultiConsume(c *gin.Context) { _ = "STUB: not implemented"; return }
