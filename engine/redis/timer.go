package redis

import (
	"time"
)

const (
	luaPumpQueueScript = `
local zset_key = KEYS[1]
local output_queue_prefix = KEYS[2]
local pool_prefix = KEYS[3]
local output_deadletter_prefix = KEYS[4]
local now = ARGV[1]
local limit = ARGV[2]

local expiredMembers = redis.call("ZRANGEBYSCORE", zset_key, 0, now, "LIMIT", 0, limit)

if #expiredMembers == 0 then
	return 0
end

for _,v in ipairs(expiredMembers) do
	local ns, q, tries, job_id = struct.unpack("Hc0Hc0HHc0", v)
	if redis.call("EXISTS", table.concat({pool_prefix, ns, q, job_id}, "/")) > 0 then
		-- only pump job to ready queue/dead letter if the job did not expire
		if tries == 0 then
			-- no more tries, move to dead letter
			local val = struct.pack("HHc0", 1, #job_id, job_id)
			redis.call("PERSIST", table.concat({pool_prefix, ns, q, job_id}, "/"))  -- remove ttl
			redis.call("LPUSH", table.concat({output_deadletter_prefix, ns, q}, "/"), val)
		else
			-- move to ready queue
			local val = struct.pack("HHc0", tonumber(tries), #job_id, job_id)
			redis.call("LPUSH", table.concat({output_queue_prefix, ns, q}, "/"), val)
		end
	end
end
redis.call("ZREM", zset_key, unpack(expiredMembers))
return #expiredMembers
`
)

// Timer is the other way of saying "delay queue". timer kick jobs into ready queue when
// it's ready.
type Timer struct {
	name     string
	redis    *RedisInstance
	interval time.Duration
	shutdown chan struct{}

	pumpSHA string
}

// NewTimer return an instance of delay queue
func NewTimer(name string, redis *RedisInstance, interval time.Duration) (*Timer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Preload the lua scripts

func (t *Timer) Name() string { _ = "STUB: not implemented"; return "" }

func (t *Timer) Add(namespace, queue, jobID string, delaySecond uint32, tries uint16) error {
	_ = "STUB: not implemented"
	return nil
}

// struct-pack the data in the format `Hc0Hc0HHc0`:
//   {namespace len}{namespace}{queue len}{queue}{tries}{jobID len}{jobID}
// length are 2-byte uint16 in little-endian

// Tick pump all due jobs to the target queue
func (t *Timer) tick() { _ = "STUB: not implemented"; return }

func (t *Timer) pump(currentSecond int64) { _ = "STUB: not implemented"; return }

// when redis restart, the script needs to be uploaded again

// There might have more expired jobs to pump

// Hurry up! accelerate pumping the due jobs

func (t *Timer) Shutdown() { _ = "STUB: not implemented"; return }

func (t *Timer) Size() (size int64, err error) { _ = "STUB: not implemented"; return 0, nil }
