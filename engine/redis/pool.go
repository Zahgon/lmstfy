package redis

import (
	"github.com/bitleak/lmstfy/engine"
)

type JobPayload struct {
	Body       []byte            `json:"body"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// Pool stores all the jobs' data. this is a global singleton per engine
// note: this `Pool` is NOT the same terminology as the EnginePool
type Pool struct {
	redis *RedisInstance
}

func NewPool(redis *RedisInstance) *Pool { _ = "STUB: not implemented"; return nil }

func PoolJobKey(j engine.Job) string { _ = "STUB: not implemented"; return "" }

func PoolJobKey2(namespace, queue, jobID string) string { _ = "STUB: not implemented"; return "" }

func PoolJobKeyPrefix(namespace, queue string) string { _ = "STUB: not implemented"; return "" }

func (p *Pool) Add(j engine.Job) (err error) { _ = "STUB: not implemented"; return nil }

// For the version 0(legacy) jobID, the payload is the body directly,
// for the version 1 jobID, the payload is a JSON string contains the body.

// SetNX return OK(true) if key didn't exist before.

// Just retry once.

// Key existed before, avoid overwriting it, so return error

func (p *Pool) Get(namespace, queue, jobID string) (*JobPayload, uint32, error) {
	_ = "STUB: not implemented"
	return nil, 0, nil
}

// Use `0` to identify indefinite TTL, NOTE: in redis ttl=0 is possible when
// the key is not recycled fast enough. but here is okay we use `0` to identify
// indefinite TTL, because we issue GET cmd before TTL cmd, so the ttl must be > 0,
// OR GET cmd would fail.

// For the version 0(legacy) jobID, the val only contains the body,
// so we need to return the val as body directly.

// For the version 1 jobID, the value is encoded as a JSON string,
// need to unmarshal it before return.

func (p *Pool) Delete(namespace, queue, jobID string) error { _ = "STUB: not implemented"; return nil }
