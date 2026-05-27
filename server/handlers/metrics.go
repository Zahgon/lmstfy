package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

type PerformanceMetrics struct {
	Latencies  *prometheus.HistogramVec
	HTTPCodes  *prometheus.CounterVec
	RateLimits *prometheus.CounterVec
}

var metrics *PerformanceMetrics

func setupMetrics() { _ = "STUB: not implemented"; return }

func CollectMetrics(c *gin.Context) { _ = "STUB: not implemented"; return }
