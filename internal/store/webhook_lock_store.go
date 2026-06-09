package store

import (
	"cron-scheduler_zzl/internal/model"
)

func (s *Store) SaveWebhook(webhook *model.Webhook) (int64, error) {
	result, err := s.DB.Exec(
		`INSERT INTO webhooks (name, url, secret, events, is_active) VALUES (?, ?, ?, ?, ?)`,
		webhook.Name, webhook.URL, webhook.Secret, webhook.Events, webhook.IsActive,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) FindWebhookByID(id int64) (*model.Webhook, error) {
	w := &model.Webhook{}
	err := s.DB.QueryRow(
		`SELECT id, name, url, secret, events, is_active, last_triggered_at, trigger_count, created_at FROM webhooks WHERE id=?`,
		id,
	).Scan(&w.ID, &w.Name, &w.URL, &w.Secret, &w.Events, &w.IsActive, &w.LastTriggeredAt, &w.TriggerCount, &w.CreatedAt)
	if err != nil {
		return nil, nil
	}
	return w, nil
}

func (s *Store) FindAllWebhooks() ([]*model.Webhook, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, url, secret, events, is_active, last_triggered_at, trigger_count, created_at FROM webhooks ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*model.Webhook
	for rows.Next() {
		w := &model.Webhook{}
		rows.Scan(&w.ID, &w.Name, &w.URL, &w.Secret, &w.Events, &w.IsActive, &w.LastTriggeredAt, &w.TriggerCount, &w.CreatedAt)
		webhooks = append(webhooks, w)
	}
	return webhooks, nil
}

func (s *Store) FindActiveWebhooks() ([]*model.Webhook, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, url, secret, events, is_active, last_triggered_at, trigger_count, created_at FROM webhooks WHERE is_active=1 ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*model.Webhook
	for rows.Next() {
		w := &model.Webhook{}
		rows.Scan(&w.ID, &w.Name, &w.URL, &w.Secret, &w.Events, &w.IsActive, &w.LastTriggeredAt, &w.TriggerCount, &w.CreatedAt)
		webhooks = append(webhooks, w)
	}
	return webhooks, nil
}

func (s *Store) UpdateWebhook(webhook *model.Webhook) error {
	_, err := s.DB.Exec(
		`UPDATE webhooks SET name=?, url=?, secret=?, events=?, is_active=? WHERE id=?`,
		webhook.Name, webhook.URL, webhook.Secret, webhook.Events, webhook.IsActive, webhook.ID,
	)
	return err
}

func (s *Store) DeleteWebhook(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM webhooks WHERE id=?`, id)
	return err
}

func (s *Store) UpdateWebhookTrigger(id int64) error {
	_, err := s.DB.Exec(
		`UPDATE webhooks SET last_triggered_at=CURRENT_TIMESTAMP, trigger_count=trigger_count+1 WHERE id=?`,
		id,
	)
	return err
}

func (s *Store) AcquireLock(resource, holder string, expiresAt string) (bool, error) {
	s.ReleaseExpiredLocks()

	result, err := s.DB.Exec(
		`INSERT INTO lock_records (resource, holder, expires_at) VALUES (?, ?, ?)`,
		resource, holder, expiresAt,
	)
	if err != nil {
		_, err2 := s.DB.Exec(
			`UPDATE lock_records SET holder=?, acquired_at=CURRENT_TIMESTAMP, expires_at=? WHERE resource=?`,
			holder, expiresAt, resource,
		)
		if err2 != nil {
			return false, err2
		}
		return true, nil
	}
	affected, _ := result.RowsAffected()
	return affected > 0, nil
}

func (s *Store) ReleaseLock(resource, holder string) error {
	_, err := s.DB.Exec(
		`DELETE FROM lock_records WHERE resource=? AND holder=?`,
		resource, holder,
	)
	return err
}

func (s *Store) ReleaseExpiredLocks() {
	s.DB.Exec(`DELETE FROM lock_records WHERE expires_at < datetime('now')`)
}

func (s *Store) IsLocked(resource string) (bool, string, error) {
	var holder string
	err := s.DB.QueryRow(
		`SELECT holder FROM lock_records WHERE resource=? AND expires_at > datetime('now')`,
		resource,
	).Scan(&holder)
	if err != nil {
		return false, "", nil
	}
	return true, holder, nil
}
