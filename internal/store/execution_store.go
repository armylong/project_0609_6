package store

import (
	"database/sql"

	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveExecution(exec *model.Execution) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO executions (task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		exec.TaskID, exec.TaskName, exec.Status, exec.Output, exec.Error, exec.ExitCode, exec.RetryCount, exec.StartedAt, exec.EndedAt, exec.Duration,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) UpdateExecution(exec *model.Execution) error {
	_, err := s.DB.Exec(
		`UPDATE executions SET status=?, output=?, error=?, exit_code=?, retry_count=?, started_at=?, ended_at=?, duration=? WHERE id=?`,
		exec.Status, exec.Output, exec.Error, exec.ExitCode, exec.RetryCount, exec.StartedAt, exec.EndedAt, exec.Duration, exec.ID,
	)
	return err
}

func (s *Store) FindExecutionByID(id int64) (*model.Execution, error) {
	e := &model.Execution{}
	err := s.DB.QueryRow(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE id=?`,
		id,
	).Scan(&e.ID, &e.TaskID, &e.TaskName, &e.Status, &e.Output, &e.Error, &e.ExitCode, &e.RetryCount, &e.StartedAt, &e.EndedAt, &e.Duration, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Store) FindExecutionsByTaskID(taskID int64, page, pageSize int) ([]*model.Execution, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE task_id=?`, taskID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE task_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		taskID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return s.scanExecutions(rows, total)
}

func (s *Store) FindAllExecutions(page, pageSize int) ([]*model.Execution, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions`).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return s.scanExecutions(rows, total)
}

func (s *Store) FindExecutionsByStatus(status model.ExecutionStatus, page, pageSize int) ([]*model.Execution, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status=?`, status).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE status=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		status, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return s.scanExecutions(rows, total)
}

func (s *Store) FindRunningExecutions() ([]*model.Execution, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE status='running' ORDER BY started_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	executions, _, err := s.scanExecutions(rows, 0)
	return executions, err
}

func (s *Store) FindRecentExecutions(limit int) ([]*model.Execution, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions ORDER BY created_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	executions, _, err := s.scanExecutions(rows, 0)
	return executions, err
}

func (s *Store) FindExecutionsByDateRange(start, end string, page, pageSize int) ([]*model.Execution, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE created_at >= ? AND created_at <= ?`, start, end).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE created_at >= ? AND created_at <= ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		start, end, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return s.scanExecutions(rows, total)
}

func (s *Store) CleanOldExecutions(days int) (int64, error) {
	result, err := s.DB.Exec(
		`DELETE FROM executions WHERE created_at < datetime('now', ? || ' days')`,
		-days,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) CountExecutionsByStatus(status string) (int64, error) {
	var count int64
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status=?`, status).Scan(&count)
	return count, err
}

func (s *Store) GetExecutionStats() (*model.ExecutionStats, error) {
	stats := &model.ExecutionStats{}

	s.DB.QueryRow(`SELECT COUNT(*) FROM executions`).Scan(&stats.TotalCount)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='success'`).Scan(&stats.SuccessCount)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='failed'`).Scan(&stats.FailedCount)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='running'`).Scan(&stats.RunningCount)
	s.DB.QueryRow(`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE status='success'`).Scan(&stats.AvgDuration)
	s.DB.QueryRow(`SELECT COALESCE(MAX(duration), 0) FROM executions WHERE status='success'`).Scan(&stats.MaxDuration)
	s.DB.QueryRow(`SELECT COALESCE(MIN(duration), 0) FROM executions WHERE status='success' AND duration > 0`).Scan(&stats.MinDuration)

	if stats.TotalCount > 0 {
		stats.SuccessRate = float64(stats.SuccessCount) / float64(stats.TotalCount) * 100
	}

	return stats, nil
}

func (s *Store) scanExecutions(rows *sql.Rows, total int64) ([]*model.Execution, int64, error) {
	var executions []*model.Execution
	for rows.Next() {
		e := &model.Execution{}
		err := rows.Scan(&e.ID, &e.TaskID, &e.TaskName, &e.Status, &e.Output, &e.Error, &e.ExitCode, &e.RetryCount, &e.StartedAt, &e.EndedAt, &e.Duration, &e.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		executions = append(executions, e)
	}
	return executions, total, nil
}
