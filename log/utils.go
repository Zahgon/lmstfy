package log

import (
	"github.com/sirupsen/logrus"
)

var (
	globalLogger *logrus.Logger
	accessLogger *logrus.Logger
)

func ReopenLogs(logDir string) error { _ = "STUB: not implemented"; return nil }

func Setup(logFormat, logDir, logLevel, backtrackLevel string) error {
	_ = "STUB: not implemented"
	return nil
}

func Get() *logrus.Logger { _ = "STUB: not implemented"; return nil }

func GetAccessLogger() *logrus.Logger { _ = "STUB: not implemented"; return nil }
