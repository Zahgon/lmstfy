package client

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Job struct {
	Namespace   string `json:"namespace"`
	Queue       string `json:"queue"`
	Data        []byte `json:"data"`
	ID          string `json:"job_id"`
	TTL         int64  `json:"ttl"`
	ElapsedMS   int64  `json:"elapsed_ms"`
	RemainTries int64  `json:"remain_tries"`
	Attributes  map[string]string
}

type JobRequest struct {
	Queue      string            `json:"queue"`
	ID         string            `json:"job_id"`
	Data       []byte            `json:"data"`
	TTL        uint32            `json:"ttl"`
	Tries      uint16            `json:"tries"`
	Delay      uint32            `json:"delay"`
	Attributes map[string]string `json:"attributes"`
}

type LmstfyClient struct {
	scheme    string
	Namespace string
	Token     string
	Host      string
	Port      int

	retry         int // retry when Publish failed (only some situations are worth of retrying)
	backOff       int // millisecond
	httpCli       *http.Client
	errorOnNilJob bool // return error when job is nil
}

const (
	maxReadTimeout      = 600 // second
	maxBatchConsumeSize = 100
)

func NewLmstfyClient(host string, port int, namespace, token string) *LmstfyClient {
	_ = "STUB: not implemented"
	return nil
}

// NewLmstfyWithClient allow using user defined http client to setup the lmstfy client
func NewLmstfyWithClient(cli *http.Client, host string, port int, namespace, token string) *LmstfyClient {
	_ = "STUB: not implemented"
	return nil
}

// EnableErrorOnNilJob would make the client return error when
// the job was nil(maybe queue was not found)
func (c *LmstfyClient) EnableErrorOnNilJob() { _ = "STUB: not implemented"; return }

func (c *LmstfyClient) ConfigRetry(retryCount int, backOffMillisecond int) {
	_ = "STUB: not implemented"
	return
}

// validateConsumeTimeout validates that the consume timeout is less than HTTP client timeout
func (c *LmstfyClient) validateConsumeTimeout(timeoutSecond uint32) *APIError {
	_ = "STUB: not implemented"
	return nil
}

// getHTTPTimeout returns the HTTP client timeout duration
func (c *LmstfyClient) getHTTPTimeout() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// Check the client timeout

// Try to get the timeout from the transport and client

// Default to maxReadTimeout

func (c *LmstfyClient) getReq(ctx context.Context, method, relativePath string, query url.Values, body []byte) (req *http.Request, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Deprecated: Use PublishJob instead
//
// Publish a new job to the queue.
//   - ttlSecond is the time-to-live of the job. If it's zero, job won't expire; if it's positive, the value is the TTL.
//   - tries is the maximum times the job can be fetched.
//   - delaySecond is the duration before the job is released for consuming. When it's zero, no delay is applied.
func (c *LmstfyClient) Publish(queue string, data []byte, ttlSecond uint32, tries uint16, delaySecond uint32) (jobID string, e error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *LmstfyClient) PublishJob(job *JobRequest) (jobID string, e error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Deprecated: Use RePublishJob instead
//
// RePublish delete(ack) the job of the queue and publish the job again.
//   - ttlSecond is the time-to-live of the job. If it's zero, job won't expire; if it's positive, the value is the TTL.
//   - tries is the maximum times the job can be fetched.
//   - delaySecond is the duration before the job is released for consuming. When it's zero, no delay is applied.
func (c *LmstfyClient) RePublish(job *Job, ttlSecond uint32, tries uint16, delaySecond uint32) (jobID string, e error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *LmstfyClient) RePublishJob(job *JobRequest) (jobID string, e error) {
	_ = "STUB: not implemented"
	return "", nil
}

// PublishWithContext a context version of Publish
func (c *LmstfyClient) PublishWithContext(ctx context.Context, queue string, data []byte, ttlSecond uint32, tries uint16, delaySecond uint32) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// PublishJobWithContext a context version of PublishJob
func (c *LmstfyClient) PublishJobWithContext(ctx context.Context, job *JobRequest) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// RePublishWithContext a context version of RePublish
func (c *LmstfyClient) RePublishWithContext(ctx context.Context, job *Job, ttlSecond uint32, tries uint16, delaySecond uint32) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// RePublishJobWithContext a context version of RePublishJob
func (c *LmstfyClient) RePublishJobWithContext(ctx context.Context, job *JobRequest) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *LmstfyClient) publish(
	ctx context.Context,
	queue,
	ackJobID string,
	data []byte,
	attributes map[string]string,
	ttlSecond uint32,
	tries uint16,
	delaySecond uint32,
) (jobID string, e error) {
	_ = "STUB: not implemented"
	return "", nil
}

// BatchPublish publish lots of jobs at one time
//   - ttlSecond is the time-to-live of the job. If it's zero, job won't expire; if it's positive, the value is the TTL.
//   - tries is the maximum times the job can be fetched.
//   - delaySecond is the duration before the job is released for consuming. When it's zero, no delay is applied.
func (c *LmstfyClient) BatchPublish(queue string, jobs []interface{}, ttlSecond uint32,
	tries uint16, delaySecond uint32,
) (jobIDs []string, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// BatchPublishWithContext a context version of BatchPublish
func (c *LmstfyClient) BatchPublishWithContext(ctx context.Context, queue string, jobs []interface{}, ttlSecond uint32, tries uint16, delaySecond uint32) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *LmstfyClient) batchPublish(ctx context.Context, queue string, jobs []interface{}, ttlSecond uint32, tries uint16, delaySecond uint32) (jobIDs []string, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Consume a job. Consuming will decrease the job's tries by 1 first.
//   - ttrSecond is the time-to-run of the job. If the job is not finished before the TTR expires,
//     the job will be released for consuming again if the `(tries - 1) > 0`.
//   - timeoutSecond is the long-polling wait time. If it's zero, this method will return immediately
//     with or without a job; if it's positive, this method would polling for new job until timeout.
func (c *LmstfyClient) Consume(queue string, ttrSecond, timeoutSecond uint32) (job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ConsumeWithFreezeTries a job. Consuming with retries will not decrease the job's tries.
//   - ttrSecond is the time-to-run of the job. If the job is not finished before the TTR expires,
//     the job will be released for consuming again if the `(tries - 1) > 0`.
//   - timeoutSecond is the long-polling wait time. If it's zero, this method will return immediately
//     with or without a job; if it's positive, this method would polling for new job until timeout.
func (c *LmstfyClient) ConsumeWithFreezeTries(queue string, ttrSecond, timeoutSecond uint32) (job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// consume a job. Consuming will decrease the job's tries by 1 first.
//   - ttrSecond is the time-to-run of the job. If the job is not finished before the TTR expires,
//     the job will be released for consuming again if the `(tries - 1) > 0`.
//   - timeoutSecond is the long-polling wait time. If it's zero, this method will return immediately
//     with or without a job; if it's positive, this method would polling for new job until timeout.
//   - free_tries was used to determine whether to decrease the tries or not when consuming, if the tries
//     decreases to 0, the job would move into dead letter. Default was false.
func (c *LmstfyClient) consume(ctx context.Context, queue string, ttrSecond, timeoutSecond uint32, freezeTries bool) (
	job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check if HTTP client timeout is larger than consume timeout

// continue

// BatchConsume consume some jobs. Consuming will decrease these jobs tries by 1 first.
//   - ttrSecond is the time-to-run of these jobs. If these jobs are not finished before the TTR expires,
//     these job will be released for consuming again if the `(tries - 1) > 0`.
//   - count is the job count of this consume. If it's zero or over 100, this method will return an error.
//     If it's positive, this method would return some jobs, and it's count is between 0 and count.
func (c *LmstfyClient) BatchConsume(queues []string, count, ttrSecond, timeoutSecond uint32) (jobs []*Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// BatchConsume consume some jobs. Consuming with freeze tries will not decrease these jobs tries.
//   - ttrSecond is the time-to-run of these jobs. If these jobs are not finished before the TTR expires,
//     these job will be released for consuming again if the `(tries - 1) > 0`.
//   - count is the job count of this consume. If it's zero or over 100, this method will return an error.
//     If it's positive, this method would return some jobs, and it's count is between 0 and count.
func (c *LmstfyClient) BatchConsumeWithFreezeTries(queues []string,
	count, ttrSecond, timeoutSecond uint32,
) (jobs []*Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// batchConsume consume some jobs. Consuming will decrease these jobs tries by 1 first.
//   - ttrSecond is the time-to-run of these jobs. If these jobs are not finished before the TTR expires,
//     these job will be released for consuming again if the `(tries - 1) > 0`.
//   - count is the job count of this consume. If it's zero or over 100, this method will return an error.
//     If it's positive, this method would return some jobs, and it's count is between 0 and count.
//   - free_tries was used to determine whether to decrease the tries or not when consuming, if the tries
//     decreases to 0, the job would move into dead letter. Default was false
func (c *LmstfyClient) batchConsume(ctx context.Context, queues []string, count, ttrSecond, timeoutSecond uint32, freezeTries bool) (jobs []*Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check if HTTP client timeout is larger than consume timeout

// continue

// Consume from multiple queues with priority.
// The order of the queues in the params implies the priority. eg.
// ConsumeFromQueues(120, 5, "queue-a", "queue-b", "queue-c")
// if all the queues have jobs to be fetched, the job in `queue-a` will be return.
func (c *LmstfyClient) ConsumeFromQueues(ttrSecond, timeoutSecond uint32, queues ...string) (job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *LmstfyClient) ConsumeFromQueuesWithFreezeTries(ttrSecond, timeoutSecond uint32, queues ...string) (job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *LmstfyClient) consumeFromQueues(ctx context.Context, ttrSecond, timeoutSecond uint32, freezeTries bool, queues ...string) (job *Job, e error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check if HTTP client timeout is larger than consume timeout

// continue

// Mark a job as finished, so it won't be retried by others.
func (c *LmstfyClient) Ack(queue, jobID string) *APIError { _ = "STUB: not implemented"; return nil }

// Get queue size. how many jobs are ready for consuming
func (c *LmstfyClient) QueueSize(queue string) (int, *APIError) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Peek the job in the head of the queue
func (c *LmstfyClient) PeekQueue(queue string) (job *Job, e *APIError) {
	_ = "STUB: not implemented"
	return nil, nil
}

// continue

// Peek a specific job data
func (c *LmstfyClient) PeekJob(queue, jobID string) (job *Job, e *APIError) {
	_ = "STUB: not implemented"
	return nil, nil
}

// continue

// Peek the deadletter of the queue
func (c *LmstfyClient) PeekDeadLetter(queue string) (deadLetterSize int, deadLetterHead string, e *APIError) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

func (c *LmstfyClient) RespawnDeadLetter(queue string, limit, ttlSecond int64) (count int, e *APIError) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *LmstfyClient) DeleteDeadLetter(queue string, limit int64) *APIError {
	_ = "STUB: not implemented"
	return nil
}

// ConsumeWithContext a context version of Consume
func (c *LmstfyClient) ConsumeWithContext(ctx context.Context, queue string, ttrSecond, timeoutSecond uint32) (*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ConsumeWithFreezeTriesWithContext a context version of ConsumeWithFreezeTries
func (c *LmstfyClient) ConsumeWithFreezeTriesWithContext(ctx context.Context, queue string, ttrSecond, timeoutSecond uint32) (*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// BatchConsumeWithContext a context version of BatchConsume
func (c *LmstfyClient) BatchConsumeWithContext(ctx context.Context, queues []string, count, ttrSecond, timeoutSecond uint32) ([]*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// BatchConsumeWithFreezeTriesWithContext a context version of BatchConsumeWithFreezeTries
func (c *LmstfyClient) BatchConsumeWithFreezeTriesWithContext(ctx context.Context, queues []string,
	count, ttrSecond, timeoutSecond uint32) ([]*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ConsumeFromQueuesWithContext a context version of ConsumeFromQueues
func (c *LmstfyClient) ConsumeFromQueuesWithContext(ctx context.Context, ttrSecond, timeoutSecond uint32,
	queues ...string) (*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ConsumeFromQueuesWithFreezeTriesWithContext a context version of ConsumeFromQueuesWithFreezeTries
func (c *LmstfyClient) ConsumeFromQueuesWithFreezeTriesWithContext(ctx context.Context, ttrSecond, timeoutSecond uint32,
	queues ...string) (*Job, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func discardResponseBody(resp io.ReadCloser) {
	_ = "STUB: not implemented"
	// discard response body, to make this connection reusable in the http connection pool
	return
}

func parseResponseError(resp *http.Response) string { _ = "STUB: not implemented"; return "" }
