package cmd

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/metric"
)

type MetricsHandler struct {
	collector *metric.MetricsCollector
}

func NewMetricsHandler(collector *metric.MetricsCollector) *MetricsHandler {
	return &MetricsHandler{collector: collector}
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	metrics := h.collector.GetMetrics()
	c.JSON(http.StatusOK, gin.H{"data": metrics})
}

func (h *MetricsHandler) GetCounters(c *gin.Context) {
	counters := h.collector.GetCounters()
	c.JSON(http.StatusOK, gin.H{"data": counters})
}

func (h *MetricsHandler) GetHistograms(c *gin.Context) {
	histograms := h.collector.GetHistograms()
	c.JSON(http.StatusOK, gin.H{"data": histograms})
}
