package redis

import (
	"context"

	"github.com/sirupsen/logrus"

	"github.com/bitleak/lmstfy/config"
)

const MaxRedisConnections = 5000

var (
	logger   *logrus.Logger
	dummyCtx = context.TODO()
)

// SetLogger will set the logger for engine
func SetLogger(l *logrus.Logger) {
	_ = "STUB: not implemented"

	// Setup set the essential config of redis engine
	return
}

func Setup(conf *config.Config) error { _ = "STUB: not implemented"; return nil }

// By Default, the timeout for RW is 3 seconds, we might get few error
// when redis server is doing AOF rewrite. We prefer data integrity over speed.
