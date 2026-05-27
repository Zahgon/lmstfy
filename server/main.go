package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/sirupsen/logrus"
	"go.uber.org/automaxprocs/maxprocs"

	"github.com/bitleak/lmstfy/auth"
	"github.com/bitleak/lmstfy/config"
	"github.com/bitleak/lmstfy/log"
	"github.com/bitleak/lmstfy/server/middleware"
	"github.com/bitleak/lmstfy/throttler"
)

type optionFlags struct {
	ConfFile         string
	PidFile          string
	ShowVersion      bool
	BackTrackLevel   string
	SkipVerification bool
}

var (
	Flags optionFlags
)

func registerSignal(shutdown chan struct{}, logsReopenCallback func()) {
	_ = "STUB: not implemented"
	return
}

func handleSignals(sig os.Signal, logsReopenCallback func()) (exitNow bool) {
	_ = "STUB: not implemented"
	return false
}

func parseFlags() { _ = "STUB: not implemented"; return }

func printVersion() { _ = "STUB: not implemented"; return }

func apiServer(conf *config.Config, accessLogger, errorLogger *logrus.Logger, devMode bool) *http.Server {
	_ = "STUB: not implemented"
	return nil
}

func adminServer(conf *config.Config, accessLogger *logrus.Logger, errorLogger *logrus.Logger) *http.Server {
	_ = "STUB: not implemented"
	return nil
}

func createPidFile(logger *logrus.Logger) { _ = "STUB: not implemented"; return }

func removePidFile() { _ = "STUB: not implemented"; return }

func postValidateConfig(ctx context.Context, conf *config.Config) error {
	_ = "STUB: not implemented"
	return nil
}

func setupEngines(conf *config.Config, l *logrus.Logger) error {
	_ = "STUB: not implemented"
	return nil
}

func main() {
	parseFlags()
	if Flags.ShowVersion {
		printVersion()
		return
	}
	conf, err := config.MustLoad(Flags.ConfFile)
	if err != nil {
		panic(fmt.Sprintf("Failed to load config file: %s", err))
	}
	if err := postValidateConfig(context.Background(), conf); err != nil {
		panic(fmt.Sprintf("Failed to post validate the config file: %s", err))
	}
	shutdown := make(chan struct{})
	err = log.Setup(conf.LogFormat, conf.LogDir, conf.LogLevel, Flags.BackTrackLevel)
	if err != nil {
		panic(fmt.Sprintf("Failed to setup logger: %s", err))
	}

	logger := log.Get()
	maxprocs.Logger(func(format string, args ...interface{}) {
		logger.Infof(format, args...)
	})
	registerSignal(shutdown, func() {
		log.ReopenLogs(conf.LogDir)
	})
	if err := setupEngines(conf, logger); err != nil {
		panic(fmt.Sprintf("Failed to setup engines, err: %s", err.Error()))
	}
	if err := auth.Setup(conf); err != nil {
		panic(fmt.Sprintf("Failed to setup auth module: %s", err))
	}
	if conf.EnableAccessLog {
		middleware.EnableAccessLog()
	}
	apiSrv := apiServer(conf, log.GetAccessLogger(), logger, Flags.SkipVerification)
	adminSrv := adminServer(conf, log.GetAccessLogger(), logger)

	createPidFile(logger)

	<-shutdown
	logger.Infof("[%d] Shutting down...", os.Getpid())
	removePidFile()
	adminSrv.Close() // Admin server does not need to be stopped gracefully
	apiSrv.Shutdown(context.Background())

	throttler.GetThrottler().Shutdown()
	logger.Infof("[%d] Bye bye", os.Getpid())
}
