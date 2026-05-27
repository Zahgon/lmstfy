package redis

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	// engine related metrics
	publishJobs           *prometheus.CounterVec
	consumeJobs           *prometheus.CounterVec
	consumeMultiJobs      *prometheus.CounterVec
	poolAddJobs           *prometheus.CounterVec
	poolGetJobs           *prometheus.CounterVec
	poolDeleteJobs        *prometheus.CounterVec
	timerAddJobs          *prometheus.CounterVec
	timerDueJobs          *prometheus.CounterVec
	timerFullBatches      *prometheus.CounterVec
	queueDirectPushJobs   *prometheus.CounterVec
	queuePopJobs          *prometheus.CounterVec
	deadletterRespawnJobs *prometheus.CounterVec
	publishQueueJobs      *prometheus.CounterVec
	consumeQueueJobs      *prometheus.CounterVec
	jobElapsedMS          *prometheus.HistogramVec
	jobAckElapsedMS       *prometheus.HistogramVec

	timerSizes      *prometheus.GaugeVec
	queueSizes      *prometheus.GaugeVec
	deadletterSizes *prometheus.GaugeVec

	// redis instance related metrics
	redisMaxMem    *prometheus.GaugeVec
	redisMemUsed   *prometheus.GaugeVec
	redisConns     *prometheus.GaugeVec
	redisBlockings *prometheus.GaugeVec
	redisKeys      *prometheus.GaugeVec
	redisExpires   *prometheus.GaugeVec
}

var (
	metrics *Metrics
)

const (
	Namespace = "infra"
	Subsystem = "lmstfy_redis"
)

func setupMetrics() { _ = "STUB: not implemented"; return }

func newCounterVecHelper(name string, labels ...string) *prometheus.CounterVec {
	_ = "STUB: not implemented"
	return nil
}

// all metrics has this common field `pool`

func newGaugeVecHelper(name string, labels ...string) *prometheus.GaugeVec {
	_ = "STUB: not implemented"
	return nil
}

func newSummaryHelper(name string, labels ...string) *prometheus.SummaryVec {
	_ = "STUB: not implemented"
	return nil
}

func newHistogramHelper(name string, labels ...string) *prometheus.HistogramVec {
	_ = "STUB: not implemented"
	return nil
}

type SizeProvider interface {
	Size() (size int64, err error)
}

type SizeMonitor struct {
	redis     *RedisInstance
	timer     *Timer
	providers map[string]SizeProvider

	rwmu sync.RWMutex
}

func NewSizeMonitor(redis *RedisInstance, timer *Timer, preloadData map[string][]string) *SizeMonitor {
	_ = "STUB: not implemented"
	return nil
}

func (m *SizeMonitor) Loop() { _ = "STUB: not implemented"; return }

func (m *SizeMonitor) MonitorIfNotExist(namespace, queue string) { _ = "STUB: not implemented"; return }

// queue and deadletter are monitored together, so only test queue

func (m *SizeMonitor) Remove(namespace, queue string) { _ = "STUB: not implemented"; return }

func (m *SizeMonitor) collect() { _ = "STUB: not implemented"; return }

func init() {
	setupMetrics()
}
