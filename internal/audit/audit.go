package audit

import (
	"database/sql"
	"fmt"
	"time"

	"cron-scheduler_zzl/internal/store"
)

type AuditLog struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	ResourceID int64    `json:"resource_id"`
	Detail    string    `json:"detail"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type AuditLogger struct {
	store *store.Store
}

func NewAuditLogger(s *store.Store) *AuditLogger {
	return &AuditLogger{store: s}
}

func (l *AuditLogger) Log(userID, action, resource string, resourceID int64, detail, ip string) error {
	_, err := l.store.DB.Exec(
		`INSERT INTO audit_logs (user_id, action, resource, resource_id, detail, ip, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, action, resource, resourceID, detail, ip, time.Now().Format("2006-01-02 15:04:05"),
	)
	return err
}

func (l *AuditLogger) FindByResource(resource string, page, pageSize int) ([]*AuditLog, int64, error) {
	var total int64
	l.store.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE resource=?`, resource).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := l.store.DB.Query(
		`SELECT id, user_id, action, resource, resource_id, detail, ip, created_at FROM audit_logs WHERE resource=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		resource, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID, &log.Detail, &log.IP, &log.CreatedAt)
		logs = append(logs, log)
	}

	return logs, total, nil
}

func (l *AuditLogger) FindByUser(userID string, page, pageSize int) ([]*AuditLog, int64, error) {
	var total int64
	l.store.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE user_id=?`, userID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := l.store.DB.Query(
		`SELECT id, user_id, action, resource, resource_id, detail, ip, created_at FROM audit_logs WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		userID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID, &log.Detail, &log.IP, &log.CreatedAt)
		logs = append(logs, log)
	}

	return logs, total, nil
}

func (l *AuditLogger) FindByAction(action string, page, pageSize int) ([]*AuditLog, int64, error) {
	var total int64
	l.store.DB.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action=?`, action).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := l.store.DB.Query(
		`SELECT id, user_id, action, resource, resource_id, detail, ip, created_at FROM audit_logs WHERE action=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		action, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID, &log.Detail, &log.IP, &log.CreatedAt)
		logs = append(logs, log)
	}

	return logs, total, nil
}

func (l *AuditLogger) FindByDateRange(start, end string, page, pageSize int) ([]*AuditLog, int64, error) {
	var total int64
	l.store.DB.QueryRow(
		`SELECT COUNT(*) FROM audit_logs WHERE created_at >= ? AND created_at <= ?`,
		start, end,
	).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := l.store.DB.Query(
		`SELECT id, user_id, action, resource, resource_id, detail, ip, created_at FROM audit_logs WHERE created_at >= ? AND created_at <= ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		start, end, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID, &log.Detail, &log.IP, &log.CreatedAt)
		logs = append(logs, log)
	}

	return logs, total, nil
}

func (l *AuditLogger) CleanOldLogs(days int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -days).Format("2006-01-02 00:00:00")
	result, err := l.store.DB.Exec(`DELETE FROM audit_logs WHERE created_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (l *AuditLogger) GetActionStats() (map[string]int64, error) {
	rows, err := l.store.DB.Query(
		`SELECT action, COUNT(*) as count FROM audit_logs GROUP BY action ORDER BY count DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]int64)
	for rows.Next() {
		var action string
		var count int64
		rows.Scan(&action, &count)
		stats[action] = count
	}

	return stats, nil
}

func EnsureAuditTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id VARCHAR(64) NOT NULL DEFAULT 'system',
		action VARCHAR(64) NOT NULL,
		resource VARCHAR(64) NOT NULL,
		resource_id INTEGER NOT NULL DEFAULT 0,
		detail TEXT NOT NULL DEFAULT '',
		ip VARCHAR(45) NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("创建审计日志表失败: %w", err)
	}
	return nil
}
