package hooks

import (
	"github.com/prometheus/client_golang/prometheus"
)

type performanceMetrics struct {
	Latencies *prometheus.HistogramVec
	QPS       *prometheus.CounterVec
}

var _metrics *performanceMetrics

const (
	_namespace = "infra"
	_subsystem = "lmstfy_redis"
)

func setupMetrics() { _ = "STUB: not implemented"; return }

func init() {
	setupMetrics()
}
