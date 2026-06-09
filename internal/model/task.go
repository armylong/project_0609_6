package model

import "time"

type TaskStatus string

const (
	TaskStatusActive   TaskStatus = "active"
	TaskStatusPaused   TaskStatus = "paused"
	TaskStatusDisabled TaskStatus = "disabled"
)

type Task struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CronExpr    string     `json:"cron_expr"`
	Command     string     `json:"command"`
	Args        string     `json:"args"`
	Timeout     int        `json:"timeout"`
	Retries     int        `json:"retries"`
	RetryDelay  int        `json:"retry_delay"`
	Status      TaskStatus `json:"status"`
	Group       string     `json:"group"`
	Tags        string     `json:"tags"`
	LastRunAt   *time.Time `json:"last_run_at"`
	NextRunAt   *time.Time `json:"next_run_at"`
	LastResult  string     `json:"last_result"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (t *Task) IsActive() bool {
	return t.Status == TaskStatusActive
}

func (t *Task) Pause() {
	t.Status = TaskStatusPaused
}

func (t *Task) Resume() {
	t.Status = TaskStatusActive
}

func (t *Task) Disable() {
	t.Status = TaskStatusDisabled
}

func NewTask(name, cronExpr, command string) *Task {
	return &Task{
		Name:     name,
		CronExpr: cronExpr,
		Command:  command,
		Status:   TaskStatusActive,
		Timeout:  300,
		Retries:  3,
		RetryDelay: 30,
	}
}

type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusSuccess   ExecutionStatus = "success"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusTimeout   ExecutionStatus = "timeout"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

type Execution struct {
	ID        int64           `json:"id"`
	TaskID    int64           `json:"task_id"`
	TaskName  string          `json:"task_name"`
	Status    ExecutionStatus `json:"status"`
	Output    string          `json:"output"`
	Error     string          `json:"error"`
	ExitCode  int             `json:"exit_code"`
	RetryCount int            `json:"retry_count"`
	StartedAt *time.Time      `json:"started_at"`
	EndedAt   *time.Time      `json:"ended_at"`
	Duration  int64           `json:"duration"`
	CreatedAt time.Time       `json:"created_at"`
}

func (e *Execution) IsFinished() bool {
	return e.Status == ExecutionStatusSuccess || e.Status == ExecutionStatusFailed || e.Status == ExecutionStatusTimeout || e.Status == ExecutionStatusCancelled
}

func (e *Execution) MarkRunning() {
	now := time.Now()
	e.Status = ExecutionStatusRunning
	e.StartedAt = &now
}

func (e *Execution) MarkSuccess(output string) {
	now := time.Now()
	e.Status = ExecutionStatusSuccess
	e.Output = output
	e.EndedAt = &now
	if e.StartedAt != nil {
		e.Duration = now.Unix() - e.StartedAt.Unix()
	}
}

func (e *Execution) MarkFailed(errStr string, exitCode int) {
	now := time.Now()
	e.Status = ExecutionStatusFailed
	e.Error = errStr
	e.ExitCode = exitCode
	e.EndedAt = &now
	if e.StartedAt != nil {
		e.Duration = now.Unix() - e.StartedAt.Unix()
	}
}

func (e *Execution) MarkTimeout() {
	now := time.Now()
	e.Status = ExecutionStatusTimeout
	e.Error = "执行超时"
	e.EndedAt = &now
	if e.StartedAt != nil {
		e.Duration = now.Unix() - e.StartedAt.Unix()
	}
}

func NewExecution(taskID int64, taskName string) *Execution {
	return &Execution{
		TaskID:    taskID,
		TaskName:  taskName,
		Status:    ExecutionStatusPending,
		CreatedAt: time.Now(),
	}
}
