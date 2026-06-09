package history

import (
	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type HistoryManager struct {
	store *store.Store
}

func NewHistoryManager(s *store.Store) *HistoryManager {
	return &HistoryManager{store: s}
}

func (m *HistoryManager) GetTaskHistory(taskID int64, page, pageSize int) ([]*model.Execution, int64, error) {
	return m.store.FindExecutionsByTaskID(taskID, page, pageSize)
}

func (m *HistoryManager) GetRecentHistory(limit int) ([]*model.Execution, error) {
	return m.store.FindRecentExecutions(limit)
}

func (m *HistoryManager) GetHistoryByDateRange(start, end string, page, pageSize int) ([]*model.Execution, int64, error) {
	return m.store.FindExecutionsByDateRange(start, end, page, pageSize)
}

func (m *HistoryManager) GetHistoryByStatus(status string, page, pageSize int) ([]*model.Execution, int64, error) {
	return m.store.FindExecutionsByStatus(model.ExecutionStatus(status), page, pageSize)
}

func (m *HistoryManager) GetExecutionStats() (*model.ExecutionStats, error) {
	return m.store.GetExecutionStats()
}

func (m *HistoryManager) CleanOldHistory(days int) (int64, error) {
	return m.store.CleanOldExecutions(days)
}

func (m *HistoryManager) GetFailedHistory(page, pageSize int) ([]*model.Execution, int64, error) {
	return m.store.FindExecutionsByStatus("failed", page, pageSize)
}

func (m *HistoryManager) GetSuccessHistory(page, pageSize int) ([]*model.Execution, int64, error) {
	return m.store.FindExecutionsByStatus("success", page, pageSize)
}
