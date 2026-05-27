package throttler

import (
	"context"
	"sync"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"

	"github.com/bitleak/lmstfy/config"
)

const (
	throttlerRedisKey = "__throttler_keys__"

	throttleIncrLuaScript = `
local key = KEYS[1]
local ttl = tonumber(ARGV[1])
local v = redis.call("incr", key)
if v == 1 then 
	redis.call("expire", key, ttl)
end
return v
`
	throttleDecrLuaScript = `
local key = KEYS[1]
local exists = redis.call("exists", key)
if exists == 1 then
	return redis.call('decr', key)
end
`
)

var (
	dummyCtx = context.TODO()
)

// Limiter is the detail limit of the token
type Limiter struct {
	Read     int64 `json:"read"`
	Write    int64 `json:"write"`
	Interval int64 `json:"interval"`
}

// TokenLimiter is limit of the token
type TokenLimiter struct {
	Namespace string  `json:"namespace"`
	Token     string  `json:"token"`
	Limiter   Limiter `json:"limiter"`
}

// Throttler is the QPS throttler for publish/consume
type Throttler struct {
	redisCli *redis.Client
	mu       sync.RWMutex
	cache    map[string]*Limiter
	stop     chan bool
	incrSHA  string
	decrSHA  string
	logger   *logrus.Logger
}

var _throttler *Throttler

func (t *Throttler) buildLimitKey(pool, namespace, token string) string {
	_ = "STUB: not implemented"
	return ""
}

func (t *Throttler) buildCounterKey(pool, namespace, token string, isRead bool) string {
	_ = "STUB: not implemented"
	return ""
}

// RemedyLimiter would remedy the limiter when consume/produce go wrong
func (t *Throttler) RemedyLimiter(pool, namespace, token string, isRead bool) error {
	_ = "STUB: not implemented"
	return nil
}

// GetAll returns all limiters
func (t *Throttler) GetAll(forceUpdate bool) []TokenLimiter { _ = "STUB: not implemented"; return nil }

// IsReachRateLimit checks whether the read or write op reached limit
func (t *Throttler) IsReachRateLimit(pool, namespace, token string, isRead bool) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// Add adds the token into the throttler,
// returns error if the token has already existed
func (t *Throttler) Add(pool, namespace, token string, limiter *Limiter) error {
	_ = "STUB: not implemented"
	return nil
}

// Get the token's limiter if exists
func (t *Throttler) Get(pool, namespace, token string) *Limiter {
	_ = "STUB: not implemented"
	return nil
}

// Set the token into the throttler
func (t *Throttler) Set(pool, namespace, token string, limiter *Limiter) error {
	_ = "STUB: not implemented"
	return nil
}

// Delete the token from the throttler
func (t *Throttler) Delete(pool, namespace, token string) error {
	_ = "STUB: not implemented"
	return nil
}

// Shutdown stops the throttler async update goroutine
func (t *Throttler) Shutdown() { _ = "STUB: not implemented"; return }

func (t *Throttler) updateLimiters() {
	_ = "STUB: not implemented"
	// CAUTION: assume throttler key set was smaller, always fetch at once
	return
}

func (t *Throttler) asyncLoop() { _ = "STUB: not implemented"; return }

func (l *Limiter) validate() error { _ = "STUB: not implemented"; return nil }

// GetThrottler returns the global throttler
func GetThrottler() *Throttler {
	_ = "STUB: not implemented"

	// Setup creates a new throttler
	return nil
}

func Setup(conf *config.RedisConf, logger *logrus.Logger) error {
	_ = "STUB: not implemented"
	return nil
}
