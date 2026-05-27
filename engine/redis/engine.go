package redis

import (
	"io"

	go_redis "github.com/go-redis/redis/v8"

	"github.com/bitleak/lmstfy/engine"
)

type RedisInstance struct {
	Name string
	Conn *go_redis.Client
}

// Engine that connects all the dots including:
// - store jobs to timer set or ready queue
// - deliver jobs to clients
// - manage dead letters
type Engine struct {
	redis   *RedisInstance
	pool    *Pool
	timer   *Timer
	meta    *MetaManager
	monitor *SizeMonitor
}

func NewEngine(redisName string, conn *go_redis.Client) (engine.Engine, error) {
	_ = "STUB: not implemented"
	return *new(engine.Engine), nil
}

func (e *Engine) Publish(job engine.Job) (jobID string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// BatchConsume consume some jobs of a queue
func (e *Engine) BatchConsume(namespace string, queues []string, count, ttrSecond, timeoutSecond uint32) (jobs []engine.Job, err error) {
	_ = "STUB: not implemented"
	return nil,

		// timeout is 0 to fast check whether there is any job in the ready queue,
		// if any, we wouldn't be blocked until the new job was published.
		nil
}

// If there is no job and consumed in block mode, wait for a single job and return

// Consume multiple queues under the same namespace. the queue order implies priority:
// the first queue in the list is of the highest priority when that queue has job ready to
// be consumed. if none of the queues has any job, then consume wait for any queue that
// has job first.
func (e *Engine) Consume(namespace string, queues []string, ttrSecond, timeoutSecond uint32) (job engine.Job, err error) {
	_ = "STUB: not implemented"
	return *new(engine.Job), nil
}

func (e *Engine) consumeMulti(namespace string, queues []string, ttrSecond, timeoutSecond uint32) (job engine.Job, err error) {
	_ = "STUB: not implemented"
	return *new(engine.Job), nil
}

// no-op

// This can happen if the job's delay time is larger than job's ttl,
// so when the timer fires the job ID, the actual job data is long gone.
// When so, we should use what's left in the timeoutSecond to keep on polling.
//
// Other scene is: A consumer DELETE the job _after_ TTR, and B consumer is
// polling on the queue, and get notified to retry the job, but only to find that
// job was deleted by A.

func (e *Engine) Delete(namespace, queue, jobID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (e *Engine) Peek(namespace, queue, optionalJobID string) (job engine.Job, err error) {
	_ = "STUB: not implemented"
	return *new(engine.Job), nil
}

// continue

// Tricky: we shouldn't return the not found error when the job was not found,
// since the job may expired(TTL was reached) and it would confuse the user, so
// we return the nil job instead of the not found error here. But if the `optionalJobID`
// was assigned we should return the not fond error.

// return jobID with nil body if the job is expired

func (e *Engine) Size(namespace, queue string) (size int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) Destroy(namespace, queue string) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) PeekDeadLetter(namespace, queue string) (size int64, jobID string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

func (e *Engine) DeleteDeadLetter(namespace, queue string, limit int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) RespawnDeadLetter(namespace, queue string, limit, ttlSecond int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// SizeOfDeadLetter return the queue size of dead letter
func (e *Engine) SizeOfDeadLetter(namespace, queue string) (size int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) Shutdown() { _ = "STUB: not implemented"; return }

func (e *Engine) DumpInfo(out io.Writer) error { _ = "STUB: not implemented"; return nil }
