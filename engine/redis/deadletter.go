package redis

const (
	luaRespawnDeadletterScript = `
local deadletter = KEYS[1]
local queue = KEYS[2]
local poolPrefix = KEYS[3]
local limit = tonumber(ARGV[1])
local respawnTTL = tonumber(ARGV[2])

for i = 1, limit do
    local data = redis.call("RPOPLPUSH", deadletter, queue)
	if data == false then
		return i - 1  -- deadletter is empty
	end
    -- unpack the jobID, and set the TTL
    local _, jobID = struct.unpack("HHc0", data)
    if respawnTTL > 0 then
		redis.call("EXPIRE", poolPrefix .. "/" .. jobID, respawnTTL)
	end
end
return limit  -- deadletter has more data when return value is >= limit
`
	luaDeleteDeadletterScript = `
local deadletter = KEYS[1]
local poolPrefix = KEYS[2]
local limit = tonumber(ARGV[1])

for i = 1, limit do
	local data = redis.call("RPOP", deadletter)
	if data == false then
		return i - 1
	end
	-- unpack the jobID, and delete the job from the job pool
	local _, jobID = struct.unpack("HHc0", data)
	redis.call("DEL", poolPrefix .. "/" .. jobID)
end
return limit
`
)

var (
	respawnDeadletterSHA string
	deleteDeadletterSHA  string
)

// Because the DeadLetter is not like Timer which is a singleton,
// DeadLetters are transient objects like Queue. So we have to preload
// the lua scripts separately.
func PreloadDeadLetterLuaScript(redis *RedisInstance) error { _ = "STUB: not implemented"; return nil }

// DeadLetter is where dead job will be buried, the job can be respawned into ready queue
type DeadLetter struct {
	redis     *RedisInstance
	namespace string
	queue     string
}

// NewDeadLetter return an instance of DeadLetter storage
func NewDeadLetter(namespace, queue string, redis *RedisInstance) (*DeadLetter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dl *DeadLetter) Name() string { _ = "STUB: not implemented"; return "" }

// Add a job to dead letter. NOTE the data format is the same
// as the ready queue (lua struct `HHc0`), by doing this we could directly pop
// the dead job back to the ready queue.
//
// NOTE: this method is not called any where except in tests, but this logic is
// implement in the timer's pump script. please refer to that.
func (dl *DeadLetter) Add(jobID string) error { _ = "STUB: not implemented"; return nil }

func (dl *DeadLetter) Peek() (size int64, jobID string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

// continue

func (dl *DeadLetter) Delete(limit int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Dead letter is empty

// This is the last batch, we should't respawn jobs exceeding the limit.

func (dl *DeadLetter) Respawn(limit, ttlSecond int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Respawn `batchSize` jobs at a time

// Dead letter is empty

// This is the last batch, we should't respawn jobs exceeding the limit.

func (dl *DeadLetter) Size() (size int64, err error) { _ = "STUB: not implemented"; return 0, nil }
