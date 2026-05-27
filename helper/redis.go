package helper

import (
	"context"

	"github.com/go-redis/redis/v8"

	"github.com/bitleak/lmstfy/config"
)

// NewRedisClient wrap the standalone and sentinel client
func NewRedisClient(conf *config.RedisConf, opt *redis.Options) (client *redis.Client) {
	_ = "STUB: not implemented"
	return nil
}

// validateRedisPersistConfig will check whether persist config of Redis is good or not
func validateRedisPersistConfig(ctx context.Context, cli *redis.Client, conf *config.RedisConf) error {
	_ = "STUB: not implemented"
	return nil
}

// ValidateRedisConfig will check the redis configuration is good or not
func ValidateRedisConfig(ctx context.Context, conf *config.RedisConf) error {
	_ = "STUB: not implemented"
	// For sentinel mode, it will only check the master persist config
	return nil
}
