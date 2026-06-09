package model

import "time"

type TaskGroup struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TaskCount   int       `json:"task_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskGroupInfo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskTagInfo struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	TaskName  string    `json:"task_name"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

func NewNotification(taskID int64, taskName, nType, title, content string) *Notification {
	return &Notification{
		TaskID:   taskID,
		TaskName: taskName,
		Type:     nType,
		Title:    title,
		Content:  content,
		IsRead:   false,
	}
}

type DashboardStats struct {
	TotalTasks         int64            `json:"total_tasks"`
	ActiveTasks        int64            `json:"active_tasks"`
	PausedTasks        int64            `json:"paused_tasks"`
	TotalExecutions    int64            `json:"total_executions"`
	SuccessCount       int64            `json:"success_count"`
	FailedCount        int64            `json:"failed_count"`
	RunningCount       int64            `json:"running_count"`
	SuccessRate        float64          `json:"success_rate"`
	AvgDuration        float64          `json:"avg_duration"`
	RecentFailures     []*Execution     `json:"recent_failures"`
	StatusDistribution map[string]int64 `json:"status_distribution"`
}

type TaskLog struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	TaskName  string    `json:"task_name"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTaskLog(taskID int64, taskName, level, message string) *TaskLog {
	return &TaskLog{
		TaskID:    taskID,
		TaskName:  taskName,
		Level:     level,
		Message:   message,
		CreatedAt: time.Now(),
	}
}

type Schedule struct {
	ID          int64     `json:"id"`
	TaskID      int64     `json:"task_id"`
	ScheduledAt string    `json:"scheduled_at"`
	Status      string    `json:"status"`
	ExecutionID int64     `json:"execution_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Webhook struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"`
	Secret          string    `json:"secret"`
	Events          string    `json:"events"`
	IsActive        bool      `json:"is_active"`
	LastTriggeredAt *time.Time `json:"last_triggered_at"`
	TriggerCount    int64     `json:"trigger_count"`
	CreatedAt       time.Time `json:"created_at"`
}

type ExecutionStats struct {
	TotalCount   int64   `json:"total_count"`
	SuccessCount int64   `json:"success_count"`
	FailedCount  int64   `json:"failed_count"`
	RunningCount int64   `json:"running_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgDuration  float64 `json:"avg_duration"`
	MaxDuration  float64 `json:"max_duration"`
	MinDuration  float64 `json:"min_duration"`
}

type DailyReport struct {
	Date          string  `json:"date"`
	TotalTasks    int64   `json:"total_tasks"`
	ActiveTasks   int64   `json:"active_tasks"`
	Executions    int64   `json:"executions"`
	SuccessCount  int64   `json:"success_count"`
	FailedCount   int64   `json:"failed_count"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDuration   float64 `json:"avg_duration"`
	MaxDuration   float64 `json:"max_duration"`
}

type TaskReport struct {
	TaskID        int64   `json:"task_id"`
	TaskName      string  `json:"task_name"`
	TotalRuns     int64   `json:"total_runs"`
	SuccessCount  int64   `json:"success_count"`
	FailedCount   int64   `json:"failed_count"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDuration   float64 `json:"avg_duration"`
	MaxDuration   float64 `json:"max_duration"`
	MinDuration   float64 `json:"min_duration"`
	LastRunAt     string  `json:"last_run_at"`
	LastResult    string  `json:"last_result"`
}

type Event struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	TaskID    int64     `json:"task_id"`
	TaskName  string    `json:"task_name"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

type WorkerStatus struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	CurrentTask string    `json:"current_task"`
	TasksDone   int64     `json:"tasks_done"`
	StartedAt   time.Time `json:"started_at"`
	LastActive  time.Time `json:"last_active"`
}
