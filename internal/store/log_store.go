package store

import (
	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveTaskLog(logEntry *model.TaskLog) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO task_logs (task_id, task_name, level, message) VALUES (?, ?, ?, ?)`,
		logEntry.TaskID, logEntry.TaskName, logEntry.Level, logEntry.Message,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindTaskLogs(taskID int64, page, pageSize int) ([]*model.TaskLog, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM task_logs WHERE task_id=?`, taskID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, level, message, created_at FROM task_logs WHERE task_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		taskID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*model.TaskLog
	for rows.Next() {
		l := &model.TaskLog{}
		rows.Scan(&l.ID, &l.TaskID, &l.TaskName, &l.Level, &l.Message, &l.CreatedAt)
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (s *Store) FindAllTaskLogs(page, pageSize int) ([]*model.TaskLog, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM task_logs`).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, level, message, created_at FROM task_logs ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*model.TaskLog
	for rows.Next() {
		l := &model.TaskLog{}
		rows.Scan(&l.ID, &l.TaskID, &l.TaskName, &l.Level, &l.Message, &l.CreatedAt)
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (s *Store) FindTaskLogsByLevel(level string, page, pageSize int) ([]*model.TaskLog, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM task_logs WHERE level=?`, level).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, level, message, created_at FROM task_logs WHERE level=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		level, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*model.TaskLog
	for rows.Next() {
		l := &model.TaskLog{}
		rows.Scan(&l.ID, &l.TaskID, &l.TaskName, &l.Level, &l.Message, &l.CreatedAt)
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (s *Store) CleanOldTaskLogs(days int) (int64, error) {
	result, err := s.DB.Exec(
		`DELETE FROM task_logs WHERE created_at < datetime('now', ? || ' days')`,
		-days,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
