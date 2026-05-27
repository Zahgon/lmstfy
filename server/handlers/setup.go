package handlers

import (
	"sync"

	"github.com/bitleak/lmstfy/config"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var setupOnce sync.Once
var _logger *logrus.Logger

var (
	DefaultTTL     string
	DefaultDelay   string
	DefaultTries   string
	DefaultTTR     string
	DefaultTimeout string
)

func Setup(l *logrus.Logger) { _ = "STUB: not implemented"; return }

func GetHTTPLogger(c *gin.Context) *logrus.Entry { _ = "STUB: not implemented"; return nil }

func SetupParamDefaults(conf *config.Config) { _ = "STUB: not implemented"; return }
