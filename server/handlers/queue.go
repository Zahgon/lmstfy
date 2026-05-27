package handlers

import (
	"github.com/gin-gonic/gin"
)

const (
	maxBatchConsumeSize = 100
	maxBulkPublishSize  = 64
	maxJobSize          = 1024 * 1024

	maxAttributeCount       = 16
	maxAttributeKeyLength   = 32
	maxAttributeValueLength = 128
	jobAttributePrefix      = "Job-Attr-"
)

// collectJobAttributes collects job attributes from HTTP headers,
// and it will be truncated if the length of key/value is longer than 256.
func collectJobAttributes(c *gin.Context) map[string]string { _ = "STUB: not implemented"; return nil }

// PUT /:namespace/:queue
// @query:
//   - delay: uint32
//   - ttl:   uint32
//   - tries: uint16
func Publish(c *gin.Context) { _ = "STUB: not implemented"; return }

// delete job whatever other publish parameters

// NOTE: ttlSecond == 0 means forever, so it's always longer than any delay

// Larger than 1 MiB

// use the legacy jobID if the version is not enabled

// PUT /:namespace/:queue/bulk
// @query:
//   - delay: uint32
//   - ttl:   uint32
//   - tries: uint16
func PublishBulk(c *gin.Context) { _ = "STUB: not implemented"; return }

// NOTE: ttlSecond == 0 means forever, so it's always longer than any delay

// Larger than 1 MiB

// use the legacy jobID if the version is not enabled

// GET /:namespace/:queue[,:queue]*
// @query:
//   - ttr:     uint32
//   - timeout: uint32
//   - count:   uint32
//
// NOTE: according to RFC3986, the URL path part can contain comma(",") ,
// so I decide to use "," as the separator of queue names
func Consume(c *gin.Context) { _ = "STUB: not implemented"; return }

// NOTE: param name should be `queues`, refer to comment in route.go

// Default to 1 minute

// Default non-blocking

// Only return a single job one request by default

// NOTE: the body will be encoded in base64

// No job available

// NOTE: the body will be encoded in base64

// DELETE /:namespace/:queue/job/:job_id
func Delete(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /:namespace/:queue/peek
func PeekQueue(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /:namespace/:queue/job/:job_id
func PeekJob(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /:namespace/:queue/size
func Size(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetDeadLetterSize return the size of dead letter
// GET /:namespace/:queue/deadletter/size
func GetDeadLetterSize(c *gin.Context) { _ = "STUB: not implemented"; return }

// GET /:namespace/:queue/deadletter
// Get the first job in the deadletter
func PeekDeadLetter(c *gin.Context) { _ = "STUB: not implemented"; return }

// continue

// PUT /:namespace/:queue/deadletter
// Respawn job(s) in the deadletter
func RespawnDeadLetter(c *gin.Context) { _ = "STUB: not implemented"; return }

// DELETE /:namespace/:queue/deadletter
// Delete job(s) in the deadletter
func DeleteDeadLetter(c *gin.Context) { _ = "STUB: not implemented"; return }

func DestroyQueue(c *gin.Context) { _ = "STUB: not implemented"; return }
