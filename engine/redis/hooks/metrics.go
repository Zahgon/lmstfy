package hooks

import (
	"context"

	"github.com/go-redis/redis/v8"
)

const (
	_contextStartTimeKey = iota + 1
	_contextSegmentKey
)

type MetricsHook struct {
	client *redis.Client
}

func NewMetricsHook(client *redis.Client) *MetricsHook { _ = "STUB: not implemented"; return nil }

func (hook MetricsHook) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

func (hook MetricsHook) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
	_ = "STUB: not implemented"
	return nil
}

func (hook MetricsHook) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

func (hook MetricsHook) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
	_ = "STUB: not implemented"
	return nil
}

func (hook MetricsHook) record(ctx context.Context, cmd string, err error) {
	_ = "STUB: not implemented"
	return
}
