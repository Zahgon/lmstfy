package handlers

import (
	"github.com/gin-gonic/gin"
)

// GET /metrics
func PrometheusMetrics(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /pools/
func ListPools(c *gin.Context) {
	_ = "STUB: not implemented"
	// TODO: support kind
	return
}

// GET /token/:namespace
func ListTokens(c *gin.Context) { _ = "STUB: not implemented"; return }

// POST /token/:namespace
func NewToken(c *gin.Context) { _ = "STUB: not implemented"; return }

// get description from either URL query or POST form
// get token from either URL query or POST form

// DELETE /token/:namespace/:token
func DeleteToken(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /limiters
func ListLimiters(c *gin.Context) { _ = "STUB: not implemented"; return }

// POST /token/:namespace/:token/limit
func AddLimiter(c *gin.Context) { _ = "STUB: not implemented"; return }

// DELETE /token/:namespace/:token/limit
func DeleteLimiter(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /token/:namespace/:token/limit
func GetLimiter(c *gin.Context) { _ = "STUB: not implemented"; return }

// PUT /token/:namespace/:token/limit
func SetLimiter(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /version
func Version(c *gin.Context) { _ = "STUB: not implemented"; return }

func PProf(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /info?pool=
// List all namespaces and queues
func EngineMetaInfo(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetAccessLogStatus return whether the accesslog was enabled or not
// GET /accesslog
func GetAccessLogStatus(c *gin.Context) { _ = "STUB: not implemented"; return }

// UpdateAccessLogStatus update the accesslog status
// POST /accesslog
func UpdateAccessLogStatus(c *gin.Context) { _ = "STUB: not implemented"; return }
