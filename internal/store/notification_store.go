package store

import (
	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveNotification(n *model.Notification) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO notifications (task_id, task_name, type, title, content) VALUES (?, ?, ?, ?, ?)`,
		n.TaskID, n.TaskName, n.Type, n.Title, n.Content,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindNotifications(page, pageSize int) ([]*model.Notification, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM notifications`).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, type, title, content, is_read, created_at FROM notifications ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*model.Notification
	for rows.Next() {
		n := &model.Notification{}
		rows.Scan(&n.ID, &n.TaskID, &n.TaskName, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.CreatedAt)
		notifications = append(notifications, n)
	}
	return notifications, total, nil
}

func (s *Store) FindUnreadNotifications(page, pageSize int) ([]*model.Notification, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM notifications WHERE is_read=0`).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, task_id, task_name, type, title, content, is_read, created_at FROM notifications WHERE is_read=0 ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*model.Notification
	for rows.Next() {
		n := &model.Notification{}
		rows.Scan(&n.ID, &n.TaskID, &n.TaskName, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.CreatedAt)
		notifications = append(notifications, n)
	}
	return notifications, total, nil
}

func (s *Store) MarkNotificationRead(id int64) error {
	_, err := s.DB.Exec(`UPDATE notifications SET is_read=1 WHERE id=?`, id)
	return err
}

func (s *Store) MarkAllNotificationsRead() error {
	_, err := s.DB.Exec(`UPDATE notifications SET is_read=1 WHERE is_read=0`)
	return err
}

func (s *Store) DeleteNotification(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM notifications WHERE id=?`, id)
	return err
}

func (s *Store) CleanOldNotifications(days int) (int64, error) {
	result, err := s.DB.Exec(
		`DELETE FROM notifications WHERE created_at < datetime('now', ? || ' days')`,
		-days,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
