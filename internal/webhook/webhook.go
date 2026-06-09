package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type WebhookManager struct {
	store *store.Store
}

func NewWebhookManager(s *store.Store) *WebhookManager {
	return &WebhookManager{store: s}
}

func (m *WebhookManager) Create(name, url, secret, events string) (*model.Webhook, error) {
	if name == "" {
		return nil, fmt.Errorf("webhook名称不能为空")
	}
	if url == "" {
		return nil, fmt.Errorf("webhook URL不能为空")
	}
	if events == "" {
		events = "task.success,task.failed"
	}

	webhook := &model.Webhook{
		Name:     name,
		URL:      url,
		Secret:   secret,
		Events:   events,
		IsActive: true,
	}

	id, err := m.store.SaveWebhook(webhook)
	if err != nil {
		return nil, err
	}
	webhook.ID = id

	return webhook, nil
}

func (m *WebhookManager) Update(id int64, name, url, secret, events string, isActive bool) error {
	webhook, err := m.store.FindWebhookByID(id)
	if err != nil || webhook == nil {
		return fmt.Errorf("webhook不存在")
	}

	if name != "" {
		webhook.Name = name
	}
	if url != "" {
		webhook.URL = url
	}
	if secret != "" {
		webhook.Secret = secret
	}
	if events != "" {
		webhook.Events = events
	}
	webhook.IsActive = isActive

	return m.store.UpdateWebhook(webhook)
}

func (m *WebhookManager) Delete(id int64) error {
	return m.store.DeleteWebhook(id)
}

func (m *WebhookManager) List() ([]*model.Webhook, error) {
	return m.store.FindAllWebhooks()
}

func (m *WebhookManager) Get(id int64) (*model.Webhook, error) {
	return m.store.FindWebhookByID(id)
}

func (m *WebhookManager) Test(id int64) error {
	webhook, err := m.store.FindWebhookByID(id)
	if err != nil || webhook == nil {
		return fmt.Errorf("webhook不存在")
	}

	payload := map[string]interface{}{
		"event_type": "test",
		"message":    "Webhook测试",
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	return sendWebhookRequest(webhook, payload)
}

func sendWebhookRequest(wh *model.Webhook, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化payload失败: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", wh.URL, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", "test")
	req.Header.Set("User-Agent", "CronScheduler/1.0")

	if wh.Secret != "" {
		mac := hmac.New(sha256.New, []byte(wh.Secret))
		mac.Write(data)
		signature := hex.EncodeToString(mac.Sum(nil))
		req.Header.Set("X-Webhook-Signature", "sha256="+signature)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook响应异常: HTTP %d", resp.StatusCode)
	}

	log.Printf("Webhook测试成功 [%s] -> %s", wh.Name, wh.URL)
	return nil
}

func (m *WebhookManager) TriggerEvent(eventType string, taskID int64, taskName string, payload interface{}) error {
	webhooks, err := m.store.FindActiveWebhooks()
	if err != nil {
		return err
	}

	for _, wh := range webhooks {
		events := strings.Split(wh.Events, ",")
		matched := false
		for _, e := range events {
			e = strings.TrimSpace(e)
			if e == "*" || e == eventType {
				matched = true
				break
			}
		}

		if !matched {
			continue
		}

		fullPayload := map[string]interface{}{
			"event_type": eventType,
			"task_id":    taskID,
			"task_name":  taskName,
			"data":       payload,
			"timestamp":  time.Now().Format(time.RFC3339),
		}

		go func(wh *model.Webhook) {
			if err := sendWebhookRequest(wh, fullPayload); err != nil {
				log.Printf("Webhook触发失败 [%s]: %v", wh.Name, err)
			} else {
				m.store.UpdateWebhookTrigger(wh.ID)
			}
		}(wh)
	}

	return nil
}
