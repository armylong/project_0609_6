package export

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"cron-scheduler_zzl/internal/model"
)

type CSVExporter struct{}

func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

func (e *CSVExporter) ExportTasks(tasks []*model.Task, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"ID", "名称", "描述", "Cron表达式", "命令", "参数", "超时", "重试次数", "重试延迟", "状态", "分组", "标签", "最后运行", "最后结果", "创建时间"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入表头失败: %w", err)
	}

	for _, task := range tasks {
		lastRun := ""
		if task.LastRunAt != nil {
			lastRun = task.LastRunAt.Format("2006-01-02 15:04:05")
		}
		record := []string{
			fmt.Sprintf("%d", task.ID),
			task.Name,
			task.Description,
			task.CronExpr,
			task.Command,
			task.Args,
			fmt.Sprintf("%d", task.Timeout),
			fmt.Sprintf("%d", task.Retries),
			fmt.Sprintf("%d", task.RetryDelay),
			string(task.Status),
			task.Group,
			task.Tags,
			lastRun,
			task.LastResult,
			task.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入记录失败: %w", err)
		}
	}

	return nil
}

func (e *CSVExporter) ExportExecutions(executions []*model.Execution, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"ID", "任务ID", "任务名称", "状态", "输出", "错误", "退出码", "重试次数", "开始时间", "结束时间", "耗时(ms)"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入表头失败: %w", err)
	}

	for _, exec := range executions {
		startedAt := ""
		if exec.StartedAt != nil {
			startedAt = exec.StartedAt.Format("2006-01-02 15:04:05")
		}
		endedAt := ""
		if exec.EndedAt != nil {
			endedAt = exec.EndedAt.Format("2006-01-02 15:04:05")
		}
		record := []string{
			fmt.Sprintf("%d", exec.ID),
			fmt.Sprintf("%d", exec.TaskID),
			exec.TaskName,
			string(exec.Status),
			exec.Output,
			exec.Error,
			fmt.Sprintf("%d", exec.ExitCode),
			fmt.Sprintf("%d", exec.RetryCount),
			startedAt,
			endedAt,
			fmt.Sprintf("%d", exec.Duration),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入记录失败: %w", err)
		}
	}

	return nil
}

type JSONExporter struct{}

func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

func (e *JSONExporter) ExportTasks(tasks []*model.Task, filePath string) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

func (e *JSONExporter) ExportExecutions(executions []*model.Execution, filePath string) error {
	data, err := json.MarshalIndent(executions, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

func (e *JSONExporter) ExportReport(report interface{}, filePath string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

type MarkdownExporter struct{}

func NewMarkdownExporter() *MarkdownExporter {
	return &MarkdownExporter{}
}

func (e *MarkdownExporter) ExportTasks(tasks []*model.Task, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	fmt.Fprintf(file, "# 任务列表\n\n")
	fmt.Fprintf(file, "导出时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(file, "| ID | 名称 | Cron表达式 | 命令 | 状态 | 分组 | 最后运行 |\n")
	fmt.Fprintf(file, "|----|------|-----------|------|------|------|----------|\n")

	for _, task := range tasks {
		lastRun := ""
		if task.LastRunAt != nil {
			lastRun = task.LastRunAt.Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(file, "| %d | %s | %s | %s | %s | %s | %s |\n",
			task.ID, task.Name, task.CronExpr, task.Command, task.Status, task.Group, lastRun)
	}

	return nil
}

func (e *MarkdownExporter) ExportExecutions(executions []*model.Execution, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	fmt.Fprintf(file, "# 执行记录\n\n")
	fmt.Fprintf(file, "导出时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(file, "| ID | 任务名称 | 状态 | 退出码 | 开始时间 | 耗时(ms) |\n")
	fmt.Fprintf(file, "|----|---------|------|--------|---------|----------|\n")

	for _, exec := range executions {
		startedAt := ""
		if exec.StartedAt != nil {
			startedAt = exec.StartedAt.Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(file, "| %d | %s | %s | %d | %s | %d |\n",
			exec.ID, exec.TaskName, exec.Status, exec.ExitCode, startedAt, exec.Duration)
	}

	return nil
}
