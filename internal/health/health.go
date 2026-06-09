package health

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"cron-scheduler_zzl/internal/store"
)

type HealthChecker struct {
	store     *store.Store
	startTime time.Time
}

func NewHealthChecker(s *store.Store) *HealthChecker {
	return &HealthChecker{
		store:     s,
		startTime: time.Now(),
	}
}

type CheckResult struct {
	Name     string
	Status   string
	Message  string
	Duration time.Duration
}

type SystemInfo struct {
	GoVersion    string
	NumGoroutine int
	NumCPU       int
	MemAllocMB   uint64
	MemSysMB     uint64
	Hostname     string
	Uptime       string
}

type HealthResult struct {
	Status    string
	Timestamp time.Time
	System    SystemInfo
	Checks    []CheckResult
}

func (h *HealthChecker) Check() *HealthResult {
	result := &HealthResult{
		Timestamp: time.Now(),
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	hostname, _ := os.Hostname()

	result.System = SystemInfo{
		GoVersion:    runtime.Version(),
		NumGoroutine: runtime.NumGoroutine(),
		NumCPU:       runtime.NumCPU(),
		MemAllocMB:   m.Alloc / 1024 / 1024,
		MemSysMB:     m.Sys / 1024 / 1024,
		Hostname:     hostname,
		Uptime:       time.Since(h.startTime).Round(time.Second).String(),
	}

	allHealthy := true

	checks := []func() CheckResult{
		h.checkDatabase,
		h.checkMemory,
		h.checkGoroutines,
	}

	for _, check := range checks {
		cr := check()
		result.Checks = append(result.Checks, cr)
		if cr.Status != "healthy" {
			allHealthy = false
		}
	}

	if allHealthy {
		result.Status = "healthy"
	} else {
		result.Status = "unhealthy"
	}

	return result
}

func (h *HealthChecker) checkDatabase() CheckResult {
	start := time.Now()
	err := h.store.Ping()
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Name:     "database",
			Status:   "unhealthy",
			Message:  fmt.Sprintf("数据库连接失败: %v", err),
			Duration: duration,
		}
	}

	return CheckResult{
		Name:     "database",
		Status:   "healthy",
		Message:  "数据库连接正常",
		Duration: duration,
	}
}

func (h *HealthChecker) checkMemory() CheckResult {
	start := time.Now()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	allocMB := m.Alloc / 1024 / 1024
	if allocMB > 1024 {
		return CheckResult{
			Name:     "memory",
			Status:   "warning",
			Message:  fmt.Sprintf("内存使用较高: %d MB", allocMB),
			Duration: time.Since(start),
		}
	}

	return CheckResult{
		Name:     "memory",
		Status:   "healthy",
		Message:  fmt.Sprintf("内存使用正常: %d MB", allocMB),
		Duration: time.Since(start),
	}
}

func (h *HealthChecker) checkGoroutines() CheckResult {
	start := time.Now()
	n := runtime.NumGoroutine()

	if n > 1000 {
		return CheckResult{
			Name:     "goroutines",
			Status:   "warning",
			Message:  fmt.Sprintf("协程数过多: %d", n),
			Duration: time.Since(start),
		}
	}

	return CheckResult{
		Name:     "goroutines",
		Status:   "healthy",
		Message:  fmt.Sprintf("协程数正常: %d", n),
		Duration: time.Since(start),
	}
}
