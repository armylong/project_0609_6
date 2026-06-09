package store

import (
	"database/sql"

	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveTask(task *model.Task) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO tasks (name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.Name, task.Description, task.CronExpr, task.Command, task.Args, task.Timeout, task.Retries, task.RetryDelay, task.Status, task.Group, task.Tags,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindTaskByID(id int64) (*model.Task, error) {
	t := &model.Task{}
	err := s.DB.QueryRow(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE id=?`,
		id,
	).Scan(&t.ID, &t.Name, &t.Description, &t.CronExpr, &t.Command, &t.Args, &t.Timeout, &t.Retries, &t.RetryDelay, &t.Status, &t.Group, &t.Tags, &t.LastRunAt, &t.NextRunAt, &t.LastResult, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Store) FindTaskByName(name string) (*model.Task, error) {
	t := &model.Task{}
	err := s.DB.QueryRow(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE name=?`,
		name,
	).Scan(&t.ID, &t.Name, &t.Description, &t.CronExpr, &t.Command, &t.Args, &t.Timeout, &t.Retries, &t.RetryDelay, &t.Status, &t.Group, &t.Tags, &t.LastRunAt, &t.NextRunAt, &t.LastResult, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Store) FindActiveTasks() ([]*model.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE status='active' ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

func (s *Store) FindAllTasks(page, pageSize int) ([]*model.Task, int64, error) {
	var total int64
	s.DB.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasks, err := s.scanTasks(rows)
	return tasks, total, err
}

func (s *Store) FindTasksByGroup(group string) ([]*model.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE group_name=? ORDER BY name ASC`,
		group,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

func (s *Store) FindTasksByStatus(status model.TaskStatus) ([]*model.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE status=? ORDER BY name ASC`,
		status,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

func (s *Store) FindTasksByTag(tag string) ([]*model.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE tags LIKE ? ORDER BY name ASC`,
		"%"+tag+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

func (s *Store) SearchTasks(keyword string) ([]*model.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, cron_expr, command, args, timeout, retries, retry_delay, status, group_name, tags, last_run_at, next_run_at, last_result, created_at, updated_at FROM tasks WHERE name LIKE ? OR description LIKE ? OR command LIKE ? ORDER BY name ASC`,
		"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

func (s *Store) UpdateTask(task *model.Task) error {
	_, err := s.DB.Exec(
		`UPDATE tasks SET name=?, description=?, cron_expr=?, command=?, args=?, timeout=?, retries=?, retry_delay=?, status=?, group_name=?, tags=?, last_run_at=?, next_run_at=?, last_result=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		task.Name, task.Description, task.CronExpr, task.Command, task.Args, task.Timeout, task.Retries, task.RetryDelay, task.Status, task.Group, task.Tags, task.LastRunAt, task.NextRunAt, task.LastResult, task.ID,
	)
	return err
}

func (s *Store) DeleteTask(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM executions WHERE task_id=?`, id)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`DELETE FROM schedules WHERE task_id=?`, id)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`DELETE FROM tasks WHERE id=?`, id)
	return err
}

func (s *Store) CountTasks() (int64, error) {
	var count int64
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count)
	return count, err
}

func (s *Store) CountTasksByStatus(status string) (int64, error) {
	var count int64
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status=?`, status).Scan(&count)
	return count, err
}

func (s *Store) scanTasks(rows *sql.Rows) ([]*model.Task, error) {
	var tasks []*model.Task
	for rows.Next() {
		t := &model.Task{}
		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CronExpr, &t.Command, &t.Args, &t.Timeout, &t.Retries, &t.RetryDelay, &t.Status, &t.Group, &t.Tags, &t.LastRunAt, &t.NextRunAt, &t.LastResult, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
