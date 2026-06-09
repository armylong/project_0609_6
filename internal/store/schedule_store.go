package store

import (
	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveSchedule(schedule *model.Schedule) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO schedules (task_id, scheduled_at, status) VALUES (?, ?, ?)`,
		schedule.TaskID, schedule.ScheduledAt, schedule.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindPendingSchedules() ([]*model.Schedule, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, scheduled_at, status, execution_id, created_at FROM schedules WHERE status='pending' AND scheduled_at <= datetime('now') ORDER BY scheduled_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanSchedules(rows)
}

func (s *Store) FindSchedulesByTaskID(taskID int64, page, pageSize int) ([]*model.Schedule, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM schedules WHERE task_id=?`, taskID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, scheduled_at, status, execution_id, created_at FROM schedules WHERE task_id=? ORDER BY scheduled_at DESC LIMIT ? OFFSET ?`,
		taskID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	schedules, err := s.scanSchedules(rows)
	return schedules, total, err
}

func (s *Store) UpdateScheduleStatus(id int64, status string, executionID int64) error {
	_, err := s.DB.Exec(
		`UPDATE schedules SET status=?, execution_id=? WHERE id=?`,
		status, executionID, id,
	)
	return err
}

func (s *Store) CleanOldSchedules(days int) (int64, error) {
	result, err := s.DB.Exec(
		`DELETE FROM schedules WHERE created_at < datetime('now', ? || ' days') AND status != 'pending'`,
		-days,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) scanSchedules(rows interface{ Close() error; Next() bool; Scan(...interface{}) error }) ([]*model.Schedule, error) {
	var schedules []*model.Schedule
	for rows.Next() {
		sc := &model.Schedule{}
		err := rows.Scan(&sc.ID, &sc.TaskID, &sc.ScheduledAt, &sc.Status, &sc.ExecutionID, &sc.CreatedAt)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, sc)
	}
	return schedules, nil
}
