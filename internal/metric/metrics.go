package metric

import (
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	TotalTasksCreated   int64 `json:"total_tasks_created"`
	TotalTasksDeleted   int64 `json:"total_tasks_deleted"`
	TotalExecutions     int64 `json:"total_executions"`
	SuccessExecutions   int64 `json:"success_executions"`
	FailedExecutions    int64 `json:"failed_executions"`
	RetriedExecutions   int64 `json:"retried_executions"`
	TotalNotifications  int64 `json:"total_notifications"`
	WebhookTriggers     int64 `json:"webhook_triggers"`
	ActiveWorkers       int64 `json:"active_workers"`
	PendingQueueSize    int64 `json:"pending_queue_size"`
	StartTime           time.Time `json:"start_time"`
	Uptime              string `json:"uptime"`
}

type MetricsCollector struct {
	metrics  *Metrics
	counters map[string]*int64
	gauges   map[string]*int64
	histories map[string]*Histogram
	mu       sync.RWMutex
}

type Histogram struct {
	buckets map[string]int64
	count   int64
	sum     float64
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		metrics:   &Metrics{StartTime: time.Now()},
		counters:  make(map[string]*int64),
		gauges:    make(map[string]*int64),
		histories: make(map[string]*Histogram),
	}
}

func (c *MetricsCollector) IncrementCounter(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if counter, ok := c.counters[name]; ok {
		atomic.AddInt64(counter, 1)
	} else {
		val := int64(1)
		c.counters[name] = &val
	}
}

func (c *MetricsCollector) SetGauge(name string, value int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.gauges[name] = &value
}

func (c *MetricsCollector) RecordDuration(name string, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if hist, ok := c.histories[name]; ok {
		hist.count++
		hist.sum += duration.Seconds()
		ms := duration.Milliseconds()
		switch {
		case ms < 100:
			hist.buckets["<100ms"]++
		case ms < 500:
			hist.buckets["100ms-500ms"]++
		case ms < 1000:
			hist.buckets["500ms-1s"]++
		case ms < 5000:
			hist.buckets["1s-5s"]++
		default:
			hist.buckets[">5s"]++
		}
	} else {
		hist := &Histogram{
			buckets: make(map[string]int64),
			count:   1,
			sum:     duration.Seconds(),
		}
		ms := duration.Milliseconds()
		switch {
		case ms < 100:
			hist.buckets["<100ms"] = 1
		case ms < 500:
			hist.buckets["100ms-500ms"] = 1
		case ms < 1000:
			hist.buckets["500ms-1s"] = 1
		case ms < 5000:
			hist.buckets["1s-5s"] = 1
		default:
			hist.buckets[">5s"] = 1
		}
		c.histories[name] = hist
	}
}

func (c *MetricsCollector) RecordTaskCreated() {
	atomic.AddInt64(&c.metrics.TotalTasksCreated, 1)
	c.IncrementCounter("tasks_created")
}

func (c *MetricsCollector) RecordTaskDeleted() {
	atomic.AddInt64(&c.metrics.TotalTasksDeleted, 1)
	c.IncrementCounter("tasks_deleted")
}

func (c *MetricsCollector) RecordExecution(status string) {
	atomic.AddInt64(&c.metrics.TotalExecutions, 1)
	switch status {
	case "success":
		atomic.AddInt64(&c.metrics.SuccessExecutions, 1)
	case "failed":
		atomic.AddInt64(&c.metrics.FailedExecutions, 1)
	}
	c.IncrementCounter("executions_" + status)
}

func (c *MetricsCollector) RecordRetry() {
	atomic.AddInt64(&c.metrics.RetriedExecutions, 1)
	c.IncrementCounter("retries")
}

func (c *MetricsCollector) RecordNotification() {
	atomic.AddInt64(&c.metrics.TotalNotifications, 1)
}

func (c *MetricsCollector) RecordWebhook() {
	atomic.AddInt64(&c.metrics.WebhookTriggers, 1)
}

func (c *MetricsCollector) SetActiveWorkers(n int64) {
	atomic.StoreInt64(&c.metrics.ActiveWorkers, n)
}

func (c *MetricsCollector) SetQueueSize(n int64) {
	atomic.StoreInt64(&c.metrics.PendingQueueSize, n)
}

func (c *MetricsCollector) GetMetrics() *Metrics {
	m := &Metrics{}
	*m = *c.metrics
	m.Uptime = time.Since(c.metrics.StartTime).Round(time.Second).String()
	return m
}

func (c *MetricsCollector) GetCounters() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]int64)
	for k, v := range c.counters {
		result[k] = atomic.LoadInt64(v)
	}
	return result
}

func (c *MetricsCollector) GetHistograms() map[string]map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]map[string]int64)
	for k, h := range c.histories {
		buckets := make(map[string]int64)
		for bk, bv := range h.buckets {
			buckets[bk] = bv
		}
		result[k] = buckets
	}
	return result
}
