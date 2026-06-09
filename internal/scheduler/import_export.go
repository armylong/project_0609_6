package scheduler

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type TaskImporter struct {
	store *store.Store
}

func NewTaskImporter(store *store.Store) *TaskImporter {
	return &TaskImporter{store: store}
}

type ImportData struct {
	Tasks []ImportTask `json:"tasks"`
}

type ImportTask struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CronExpr    string `json:"cron_expr"`
	Command     string `json:"command"`
	Args        string `json:"args"`
	Timeout     int    `json:"timeout"`
	Retries     int    `json:"retries"`
	RetryDelay  int    `json:"retry_delay"`
	Group       string `json:"group"`
	Tags        string `json:"tags"`
}

func (imp *TaskImporter) ImportFromFile(filePath string) (int, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("读取文件失败: %w", err)
	}

	var importData ImportData
	if err := json.Unmarshal(data, &importData); err != nil {
		return 0, fmt.Errorf("解析JSON失败: %w", err)
	}

	count := 0
	for _, t := range importData.Tasks {
		task := model.NewTask(t.Name, t.CronExpr, t.Command)
		task.Description = t.Description
		task.Args = t.Args
		task.Group = t.Group
		task.Tags = t.Tags
		if t.Timeout > 0 {
			task.Timeout = t.Timeout
		}
		if t.Retries >= 0 {
			task.Retries = t.Retries
		}
		if t.RetryDelay > 0 {
			task.RetryDelay = t.RetryDelay
		}

		existing, _ := imp.store.FindTaskByName(t.Name)
		if existing != nil {
			continue
		}

		if _, err := imp.store.SaveTask(task); err != nil {
			continue
		}
		count++
	}

	return count, nil
}

type TaskExporter struct {
	store *store.Store
}

func NewTaskExporter(store *store.Store) *TaskExporter {
	return &TaskExporter{store: store}
}

func (exp *TaskExporter) ExportToFile(filePath string, group string) error {
	var tasks []*model.Task
	var err error

	if group != "" {
		tasks, err = exp.store.FindTasksByGroup(group)
	} else {
		tasks, _, err = exp.store.FindAllTasks(1, 1000)
	}

	if err != nil {
		return fmt.Errorf("获取任务失败: %w", err)
	}

	exportData := ImportData{
		Tasks: make([]ImportTask, len(tasks)),
	}

	for i, t := range tasks {
		exportData.Tasks[i] = ImportTask{
			Name:        t.Name,
			Description: t.Description,
			CronExpr:    t.CronExpr,
			Command:     t.Command,
			Args:        t.Args,
			Timeout:     t.Timeout,
			Retries:     t.Retries,
			RetryDelay:  t.RetryDelay,
			Group:       t.Group,
			Tags:        t.Tags,
		}
	}

	data, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

type ExecutionReporter struct {
	store *store.Store
}

func NewExecutionReporter(store *store.Store) *ExecutionReporter {
	return &ExecutionReporter{store: store}
}

type DailyReport struct {
	Date         string `json:"date"`
	TotalRuns    int64  `json:"total_runs"`
	SuccessRuns  int64  `json:"success_runs"`
	FailedRuns   int64  `json:"failed_runs"`
	SuccessRate  float64 `json:"success_rate"`
	AvgDuration  float64 `json:"avg_duration"`
}

type TaskReport struct {
	TaskID      int64   `json:"task_id"`
	TaskName    string  `json:"task_name"`
	TotalRuns   int64   `json:"total_runs"`
	SuccessRuns int64   `json:"success_runs"`
	FailedRuns  int64   `json:"failed_runs"`
	SuccessRate float64 `json:"success_rate"`
	AvgDuration float64 `json:"avg_duration"`
	LastRunAt   string  `json:"last_run_at"`
	LastResult  string  `json:"last_result"`
}

func (r *ExecutionReporter) GetDailyReport(days int) ([]*DailyReport, error) {
	reports := make([]*DailyReport, days)

	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		report := &DailyReport{Date: date}

		r.store.DB.QueryRow(
			`SELECT COUNT(*) FROM executions WHERE DATE(created_at)=?`, date,
		).Scan(&report.TotalRuns)

		r.store.DB.QueryRow(
			`SELECT COUNT(*) FROM executions WHERE DATE(created_at)=? AND status='success'`, date,
		).Scan(&report.SuccessRuns)

		r.store.DB.QueryRow(
			`SELECT COUNT(*) FROM executions WHERE DATE(created_at)=? AND status='failed'`, date,
		).Scan(&report.FailedRuns)

		if report.TotalRuns > 0 {
			report.SuccessRate = float64(report.SuccessRuns) / float64(report.TotalRuns) * 100
		}

		r.store.DB.QueryRow(
			`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE DATE(created_at)=? AND status='success'`, date,
		).Scan(&report.AvgDuration)

		reports[i] = report
	}

	return reports, nil
}

func (r *ExecutionReporter) GetTaskReport(taskID int64) (*TaskReport, error) {
	report := &TaskReport{TaskID: taskID}

	task, err := r.store.FindTaskByID(taskID)
	if err != nil || task == nil {
		return nil, fmt.Errorf("任务不存在")
	}

	report.TaskName = task.Name
	report.LastResult = task.LastResult
	if task.LastRunAt != nil {
		report.LastRunAt = task.LastRunAt.Format("2006-01-02 15:04:05")
	}

	r.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=?`, taskID,
	).Scan(&report.TotalRuns)

	r.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=? AND status='success'`, taskID,
	).Scan(&report.SuccessRuns)

	r.store.DB.QueryRow(
		`SELECT COUNT(*) FROM executions WHERE task_id=? AND status='failed'`, taskID,
	).Scan(&report.FailedRuns)

	if report.TotalRuns > 0 {
		report.SuccessRate = float64(report.SuccessRuns) / float64(report.TotalRuns) * 100
	}

	r.store.DB.QueryRow(
		`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE task_id=? AND status='success'`, taskID,
	).Scan(&report.AvgDuration)

	return report, nil
}
