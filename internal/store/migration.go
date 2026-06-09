package store

import (
	"database/sql"
	"fmt"
)

func runMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			cron_expr VARCHAR(64) NOT NULL,
			command TEXT NOT NULL,
			args TEXT NOT NULL DEFAULT '',
			timeout INTEGER NOT NULL DEFAULT 300,
			retries INTEGER NOT NULL DEFAULT 3,
			retry_delay INTEGER NOT NULL DEFAULT 30,
			status VARCHAR(16) NOT NULL DEFAULT 'active',
			group_name VARCHAR(64) NOT NULL DEFAULT 'default',
			tags VARCHAR(256) NOT NULL DEFAULT '',
			last_run_at DATETIME,
			next_run_at DATETIME,
			last_result VARCHAR(16) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS executions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			task_name VARCHAR(128) NOT NULL DEFAULT '',
			status VARCHAR(16) NOT NULL DEFAULT 'pending',
			output TEXT NOT NULL DEFAULT '',
			error TEXT NOT NULL DEFAULT '',
			exit_code INTEGER NOT NULL DEFAULT 0,
			retry_count INTEGER NOT NULL DEFAULT 0,
			started_at DATETIME,
			ended_at DATETIME,
			duration INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL DEFAULT 0,
			task_name VARCHAR(128) NOT NULL DEFAULT '',
			type VARCHAR(32) NOT NULL DEFAULT '',
			title VARCHAR(256) NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			is_read INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL DEFAULT 0,
			task_name VARCHAR(128) NOT NULL DEFAULT '',
			level VARCHAR(16) NOT NULL DEFAULT 'info',
			message TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_groups (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(64) NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			color VARCHAR(16) NOT NULL DEFAULT '#3498db',
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(64) NOT NULL UNIQUE,
			color VARCHAR(16) NOT NULL DEFAULT '#95a5a6',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS schedules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			scheduled_at DATETIME NOT NULL,
			status VARCHAR(16) NOT NULL DEFAULT 'pending',
			execution_id INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS webhooks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			url VARCHAR(512) NOT NULL,
			secret VARCHAR(256) NOT NULL DEFAULT '',
			events VARCHAR(256) NOT NULL DEFAULT 'task.success,task.failed',
			is_active INTEGER NOT NULL DEFAULT 1,
			last_triggered_at DATETIME,
			trigger_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS lock_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			resource VARCHAR(128) NOT NULL UNIQUE,
			holder VARCHAR(128) NOT NULL,
			acquired_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_group ON tasks(group_name)`,
		`CREATE INDEX IF NOT EXISTS idx_executions_task ON executions(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_executions_status ON executions(status)`,
		`CREATE INDEX IF NOT EXISTS idx_executions_created ON executions(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_read ON notifications(is_read)`,
		`CREATE INDEX IF NOT EXISTS idx_task_logs_task ON task_logs(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_task_logs_created ON task_logs(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_schedules_task ON schedules(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_schedules_status ON schedules(status)`,
		`CREATE INDEX IF NOT EXISTS idx_schedules_scheduled ON schedules(scheduled_at)`,
		`CREATE INDEX IF NOT EXISTS idx_lock_records_resource ON lock_records(resource)`,
		`CREATE INDEX IF NOT EXISTS idx_lock_records_expires ON lock_records(expires_at)`,
	}

	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("迁移 %d 失败: %w", i+1, err)
		}
	}

	return nil
}
