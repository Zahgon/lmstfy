package redis

import (
	"github.com/bitleak/lmstfy/engine"
)

const (
	luaRPOPMultiQueuesScript = `
	for _, queue in ipairs(KEYS) do
		local v = redis.call("RPOP", queue)
		if v ~= false then
			return {queue, v}
		end
	end
	return {"", ""}
`
)

var rpopMultiQueuesSHA string

type QueueName struct {
	Namespace string
	Queue     string
}

func (k *QueueName) String() string { _ = "STUB: not implemented"; return "" }

func (k *QueueName) Decode(str string) error { _ = "STUB: not implemented"; return nil }

// Queue is the "ready queue" that has all the jobs that can be consumed right now
type Queue struct {
	name  QueueName
	redis *RedisInstance
	timer *Timer

	destroySHA string
}

func NewQueue(namespace, queue string, redis *RedisInstance, timer *Timer) *Queue {
	_ = "STUB: not implemented"
	return nil
}

// NOTE: deadletter and queue are actually the same data structure, we could reuse the lua script
// to empty the redis list (used as queue here). all we need to do is pass the queue name as the
// deadletter name.

func (q *Queue) Name() string { _ = "STUB: not implemented"; return "" }

// Push a job into the queue, the job data format: {tries}{job id}
func (q *Queue) Push(j engine.Job, tries uint16) error { _ = "STUB: not implemented"; return nil }

// Wrong queue for the job

// Pop a job. If the tries > 0, add job to the "in-flight" timer with timestamp
// set to `TTR + now()`; Or we might just move the job to "dead-letter".
func (q *Queue) Poll(timeoutSecond, ttrSecond uint32) (jobID string, tries uint16, err error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

// Return number of the current in-queue jobs
func (q *Queue) Size() (size int64, err error) { _ = "STUB: not implemented"; return 0, nil }

// Peek a right-most element in the list without popping it
func (q *Queue) Peek() (jobID string, tries uint16, err error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

// continue

func (q *Queue) Destroy() (count int64, err error) { _ = "STUB: not implemented"; return 0, nil }

// Dead letter is empty

func PreloadQueueLuaScript(redis *RedisInstance) error { _ = "STUB: not implemented"; return nil }

func popMultiQueues(redis *RedisInstance, queueNames []string) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// queueName and value is empty means rpop without any values

// Poll from multiple queues using blocking method; OR pop a job from one queue using non-blocking method
func PollQueues(redis *RedisInstance, timer *Timer, queueNames []QueueName,
	timeoutSecond, ttrSecond uint32,
) (queueName *QueueName, jobID string, retries uint16, err error) {
	_ = "STUB: not implemented"
	return nil, "", 0, nil
}

// Blocking poll

// Non-Blocking fetch
// Just to be coherent with BRPop return values

// continue

// NOTE: tries is not decreased

// Pack (tries, jobID) into lua struct pack of format "HHHc0", in lua this can be done:
//
//	```local data = struct.pack("HHc0", tries, #job_id, job_id)```
func structPack(tries uint16, jobID string) (data string) { _ = "STUB: not implemented"; return "" }

// Unpack the "HHc0" lua struct format, in lua this can be done:
//
//	```local tries, job_id = struct.unpack("HHc0", data)```
func structUnpack(data string) (tries uint16, jobID string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}
