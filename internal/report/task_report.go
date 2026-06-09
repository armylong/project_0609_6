package report

import (
	"fmt"
	"os"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type TaskReportGenerator struct {
	store *store.Store
}

func NewTaskReportGenerator(s *store.Store) *TaskReportGenerator {
	return &TaskReportGenerator{store: s}
}

func (g *TaskReportGenerator) Generate(taskID int64) (*model.TaskReport, error) {
	report := &model.TaskReport{TaskID: taskID}

	var taskName string
	g.store.DB.QueryRow(`SELECT name FROM tasks WHERE id=?`, taskID).Scan(&taskName)
	report.TaskName = taskName

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=?`,
		taskID,
	).Scan(&report.TotalRuns)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=? AND status='success'`,
		taskID,
	).Scan(&report.SuccessCount)

	g.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=? AND status='failed'`,
		taskID,
	).Scan(&report.FailedCount)

	if report.TotalRuns > 0 {
		report.SuccessRate = float64(report.SuccessCount) / float64(report.TotalRuns) * 100
	}

	g.store.DB.QueryRow(
		`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE task_id=? AND status='success'`,
		taskID,
	).Scan(&report.AvgDuration)

	g.store.DB.QueryRow(
		`SELECT COALESCE(MAX(duration), 0) FROM executions WHERE task_id=? AND status='success'`,
		taskID,
	).Scan(&report.MaxDuration)

	g.store.DB.QueryRow(
		`SELECT COALESCE(MIN(duration), 0) FROM executions WHERE task_id=? AND status='success' AND duration > 0`,
		taskID,
	).Scan(&report.MinDuration)

	g.store.DB.QueryRow(
		`SELECT COALESCE(last_run_at, '') FROM tasks WHERE id=?`,
		taskID,
	).Scan(&report.LastRunAt)

	g.store.DB.QueryRow(
		`SELECT COALESCE(last_result, '') FROM tasks WHERE id=?`,
		taskID,
	).Scan(&report.LastResult)

	return report, nil
}

func (g *TaskReportGenerator) GenerateAll() ([]*model.TaskReport, error) {
	rows, err := g.store.DB.Query(`SELECT id FROM tasks ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []*model.TaskReport
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		rpt, err := g.Generate(id)
		if err != nil {
			continue
		}
		reports = append(reports, rpt)
	}
	return reports, nil
}

func (g *TaskReportGenerator) PrintReport(report *model.TaskReport) {
	fmt.Fprintf(os.Stderr, "\n═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  任务报告 - %s\n", report.TaskName)
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  总运行次数:   %d\n", report.TotalRuns)
	fmt.Fprintf(os.Stderr, "  成功次数:     %d\n", report.SuccessCount)
	fmt.Fprintf(os.Stderr, "  失败次数:     %d\n", report.FailedCount)
	fmt.Fprintf(os.Stderr, "  成功率:       %.1f%%\n", report.SuccessRate)
	fmt.Fprintf(os.Stderr, "  平均耗时:     %.0fms\n", report.AvgDuration)
	fmt.Fprintf(os.Stderr, "  最大耗时:     %.0fms\n", report.MaxDuration)
	fmt.Fprintf(os.Stderr, "  最小耗时:     %.0fms\n", report.MinDuration)
	fmt.Fprintf(os.Stderr, "  最后运行:     %s\n", report.LastRunAt)
	fmt.Fprintf(os.Stderr, "  最后结果:     %s\n", report.LastResult)
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
}

func (g *TaskReportGenerator) PrintAllReports(reports []*model.TaskReport) {
	fmt.Fprintf(os.Stderr, "\n═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  全部任务报告\n")
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
	fmt.Fprintf(os.Stderr, "  %-20s %6s %6s %6s %8s %8s\n",
		"任务名", "运行", "成功", "失败", "成功率", "平均耗时")
	fmt.Fprintf(os.Stderr, "  %-20s %6s %6s %6s %8s %8s\n",
		"──────", "────", "────", "────", "──────", "────────")

	for _, r := range reports {
		fmt.Fprintf(os.Stderr, "  %-20s %6d %6d %6d %7.1f%% %7.0fms\n",
			r.TaskName, r.TotalRuns, r.SuccessCount, r.FailedCount,
			r.SuccessRate, r.AvgDuration)
	}
	fmt.Fprintf(os.Stderr, "═══════════════════════════════════════\n")
}
