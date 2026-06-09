package cmd

import (
	"fmt"
	"os"

	"cron-scheduler_zzl/internal/health"
	"cron-scheduler_zzl/internal/store"
	"cron-scheduler_zzl/internal/version"
)

type SystemCmd struct {
	healthChecker *health.HealthChecker
}

func NewSystemCmd(s *store.Store) *SystemCmd {
	return &SystemCmd{
		healthChecker: health.NewHealthChecker(s),
	}
}

func (c *SystemCmd) RunVersion() {
	fmt.Fprintf(os.Stderr, "%s\n", version.GetFullVersion())
}

func (c *SystemCmd) RunHealthCheck() {
	result := c.healthChecker.Check()

	fmt.Fprintf(os.Stderr, "\n系统健康检查\n")
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  总体状态: %s\n", result.Status)
	fmt.Fprintf(os.Stderr, "  检查时间: %s\n", result.Timestamp.Format("2006-01-02 15:04:05"))

	fmt.Fprintf(os.Stderr, "\n  系统信息:\n")
	fmt.Fprintf(os.Stderr, "    Go版本:     %s\n", result.System.GoVersion)
	fmt.Fprintf(os.Stderr, "    协程数:     %d\n", result.System.NumGoroutine)
	fmt.Fprintf(os.Stderr, "    CPU数:      %d\n", result.System.NumCPU)
	fmt.Fprintf(os.Stderr, "    内存分配:   %d MB\n", result.System.MemAllocMB)
	fmt.Fprintf(os.Stderr, "    系统内存:   %d MB\n", result.System.MemSysMB)
	fmt.Fprintf(os.Stderr, "    主机名:     %s\n", result.System.Hostname)
	fmt.Fprintf(os.Stderr, "    运行时间:   %s\n", result.System.Uptime)

	fmt.Fprintf(os.Stderr, "\n  健康检查项:\n")
	for _, check := range result.Checks {
		status := "✓"
		if check.Status != "healthy" {
			status = "✗"
		}
		fmt.Fprintf(os.Stderr, "    %s %-12s %s (%v)\n", status, check.Name, check.Message, check.Duration)
	}

	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")

	if result.Status != "healthy" {
		os.Exit(1)
	}
}

func (c *SystemCmd) RunInfo() {
	info := version.GetVersionInfo()

	fmt.Fprintf(os.Stderr, "\n系统信息\n")
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  版本:       %s\n", info["version"])
	fmt.Fprintf(os.Stderr, "  Git提交:    %s\n", info["git_commit"])
	fmt.Fprintf(os.Stderr, "  构建日期:   %s\n", info["build_date"])
	fmt.Fprintf(os.Stderr, "  Go版本:     %s\n", info["go_version"])
	fmt.Fprintf(os.Stderr, "  平台:       %s\n", info["platform"])
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
}
