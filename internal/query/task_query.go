package query

import (
	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type TaskQuery struct {
	store *store.Store
}

func NewTaskQuery(store *store.Store) *TaskQuery {
	return &TaskQuery{store: store}
}

func (q *TaskQuery) GetTask(id int64) (*model.Task, error) {
	return q.store.FindTaskByID(id)
}

func (q *TaskQuery) GetTaskByName(name string) (*model.Task, error) {
	return q.store.FindTaskByName(name)
}

func (q *TaskQuery) ListTasks(page, pageSize int) ([]*model.Task, int64, error) {
	return q.store.FindAllTasks(page, pageSize)
}

func (q *TaskQuery) ListActiveTasks() ([]*model.Task, error) {
	return q.store.FindActiveTasks()
}

func (q *TaskQuery) ListTasksByGroup(group string) ([]*model.Task, error) {
	return q.store.FindTasksByGroup(group)
}

func (q *TaskQuery) ListTasksByStatus(status model.TaskStatus) ([]*model.Task, error) {
	return q.store.FindTasksByStatus(status)
}

func (q *TaskQuery) GetExecution(id int64) (*model.Execution, error) {
	return q.store.FindExecutionByID(id)
}

func (q *TaskQuery) ListExecutionsByTask(taskID int64, page, pageSize int) ([]*model.Execution, int64, error) {
	return q.store.FindExecutionsByTaskID(taskID, page, pageSize)
}

func (q *TaskQuery) ListAllExecutions(page, pageSize int) ([]*model.Execution, int64, error) {
	return q.store.FindAllExecutions(page, pageSize)
}

func (q *TaskQuery) ListExecutionsByStatus(status model.ExecutionStatus, page, pageSize int) ([]*model.Execution, int64, error) {
	return q.store.FindExecutionsByStatus(status, page, pageSize)
}

func (q *TaskQuery) ListRunningExecutions() ([]*model.Execution, error) {
	return q.store.FindRunningExecutions()
}

func (q *TaskQuery) GetDashboardStats() (*model.DashboardStats, error) {
	return q.store.GetDashboardStats()
}

func (q *TaskQuery) GetGroups() ([]*model.TaskGroup, error) {
	return q.store.GetGroups()
}

func (q *TaskQuery) ListNotifications(page, pageSize int) ([]*model.Notification, int64, error) {
	return q.store.FindNotifications(page, pageSize)
}

func (q *TaskQuery) ListTaskLogs(taskID int64, page, pageSize int) ([]*model.TaskLog, int64, error) {
	return q.store.FindTaskLogs(taskID, page, pageSize)
}

func (q *TaskQuery) ListAllTasks() ([]*model.Task, error) {
	tasks, _, err := q.store.FindAllTasks(1, 10000)
	return tasks, err
}
