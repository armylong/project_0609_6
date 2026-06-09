package report

import (
	"fmt"
	"os"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type DailyReportGenerator struct {
	store *store.Store
}

func NewDailyReportGenerator(s *store.Store) *DailyReportGenerator {
	return &DailyReportGenerator{store: s}
}

func (g *DailyReportGenerator) Generate(date string) (*model.DailyReport, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	report := &model.DailyReport{
		Date: date,
	}

	start := date + " 00:00:00"
	end := date + " 23:59:59"

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE created_at <= ?`,
		end,
	).Scan(&report.TotalTasks)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE status='active' AND created_at <= ?`,
		end,
	).Scan(&report.ActiveTasks)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&report.Executions)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE status='success' AND created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&report.SuccessCount)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE status='failed' AND created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&report.FailedCount)

	if report.Executions > 0 {
		report.SuccessRate = float64(report.SuccessCount) / float64(report.Executions) * 100
	}

	g.store.DB.QueryRow(
		`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE status='success' AND created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&report.AvgDuration)

	g.store.DB.QueryRow(
		`SELECT COALESCE(MAX(duration), 0) FROM executions WHERE status='success' AND created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&report.MaxDuration)

	return report, nil
}

func (g *DailyReportGenerator) PrintReport(report *model.DailyReport) {
	fmt.Fprintf(os.Stderr, "\n═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  每日报告 - %s\n", report.Date)
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  任务总数:     %d\n", report.TotalTasks)
	fmt.Fprintf(os.Stderr, "  活跃任务:     %d\n", report.ActiveTasks)
	fmt.Fprintf(os.Stderr, "  执行次数:     %d\n", report.Executions)
	fmt.Fprintf(os.Stderr, "  成功次数:     %d\n", report.SuccessCount)
	fmt.Fprintf(os.Stderr, "  失败次数:     %d\n", report.FailedCount)
	fmt.Fprintf(os.Stderr, "  成功率:       %.1f%%\n", report.SuccessRate)
	fmt.Fprintf(os.Stderr, "  平均耗时:     %.0fms\n", report.AvgDuration)
	fmt.Fprintf(os.Stderr, "  最大耗时:     %.0fms\n", report.MaxDuration)
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
}
