package store

import (
	"cron-scheduler_zzl/internal/model"
)

func (s *Store) GetDashboardStats() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{
		StatusDistribution: make(map[string]int64),
	}

	s.DB.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&stats.TotalTasks)
	s.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status='active'`).Scan(&stats.ActiveTasks)
	s.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status='paused'`).Scan(&stats.PausedTasks)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions`).Scan(&stats.TotalExecutions)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='success'`).Scan(&stats.SuccessCount)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='failed'`).Scan(&stats.FailedCount)
	s.DB.QueryRow(`SELECT COUNT(*) FROM executions WHERE status='running'`).Scan(&stats.RunningCount)

	if stats.TotalExecutions > 0 {
		stats.SuccessRate = float64(stats.SuccessCount) / float64(stats.TotalExecutions) * 100
	}

	s.DB.QueryRow(`SELECT COALESCE(AVG(duration), 0) FROM executions WHERE status='success'`).Scan(&stats.AvgDuration)

	rows, err := s.DB.Query(`SELECT status, COUNT(*) FROM tasks GROUP BY status`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var status string
			var count int64
			rows.Scan(&status, &count)
			stats.StatusDistribution[status] = count
		}
	}

	rows2, err := s.DB.Query(
		`SELECT id, task_id, task_name, status, output, error, exit_code, retry_count, started_at, ended_at, duration, created_at FROM executions WHERE status='failed' ORDER BY created_at DESC LIMIT 5`,
	)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			e := &model.Execution{}
			rows2.Scan(&e.ID, &e.TaskID, &e.TaskName, &e.Status, &e.Output, &e.Error, &e.ExitCode, &e.RetryCount, &e.StartedAt, &e.EndedAt, &e.Duration, &e.CreatedAt)
			stats.RecentFailures = append(stats.RecentFailures, e)
		}
	}

	return stats, nil
}

func (s *Store) GetGroups() ([]*model.TaskGroup, error) {
	rows, err := s.DB.Query(
		`SELECT group_name, COUNT(*) as task_count FROM tasks GROUP BY group_name ORDER BY group_name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*model.TaskGroup
	for rows.Next() {
		g := &model.TaskGroup{}
		rows.Scan(&g.Name, &g.TaskCount)
		groups = append(groups, g)
	}
	return groups, nil
}

func (s *Store) SaveGroup(group *model.TaskGroupInfo) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT OR REPLACE INTO task_groups (name, description, color, sort_order) VALUES (?, ?, ?, ?)`,
		group.Name, group.Description, group.Color, group.SortOrder,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindGroupByName(name string) (*model.TaskGroupInfo, error) {
	g := &model.TaskGroupInfo{}
	err := s.DB.QueryRow(
		`SELECT id, name, description, color, sort_order, created_at FROM task_groups WHERE name=?`,
		name,
	).Scan(&g.ID, &g.Name, &g.Description, &g.Color, &g.SortOrder, &g.CreatedAt)
	if err != nil {
		return nil, nil
	}
	return g, nil
}

func (s *Store) FindAllGroups() ([]*model.TaskGroupInfo, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, description, color, sort_order, created_at FROM task_groups ORDER BY sort_order ASC, name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*model.TaskGroupInfo
	for rows.Next() {
		g := &model.TaskGroupInfo{}
		rows.Scan(&g.ID, &g.Name, &g.Description, &g.Color, &g.SortOrder, &g.CreatedAt)
		groups = append(groups, g)
	}
	return groups, nil
}

func (s *Store) DeleteGroup(name string) error {
	_, err := s.DB.Exec(`DELETE FROM task_groups WHERE name=?`, name)
	return err
}

func (s *Store) SaveTag(tag *model.TaskTagInfo) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT OR REPLACE INTO task_tags (name, color) VALUES (?, ?)`,
		tag.Name, tag.Color,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindAllTags() ([]*model.TaskTagInfo, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, color, created_at FROM task_tags ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []*model.TaskTagInfo
	for rows.Next() {
		t := &model.TaskTagInfo{}
		rows.Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt)
		tags = append(tags, t)
	}
	return tags, nil
}

func (s *Store) DeleteTag(name string) error {
	_, err := s.DB.Exec(`DELETE FROM task_tags WHERE name=?`, name)
	return err
}
