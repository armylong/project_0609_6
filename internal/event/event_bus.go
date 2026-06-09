package event

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type EventBus struct {
	store    *store.Store
	handlers map[string][]EventHandler
	webhooks []*model.Webhook
	mu       sync.RWMutex
}

type EventHandler func(event *model.Event)

func NewEventBus(s *store.Store) *EventBus {
	return &EventBus{
		store:    s,
		handlers: make(map[string][]EventHandler),
	}
}

func (b *EventBus) Subscribe(eventType string, handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

func (b *EventBus) Publish(eventType string, taskID int64, taskName string, payload interface{}) {
	b.mu.RLock()
	handlers := b.handlers[eventType]
	b.mu.RUnlock()

	payloadBytes, _ := json.Marshal(payload)
	event := &model.Event{
		Type:     eventType,
		TaskID:   taskID,
		TaskName: taskName,
		Payload:  string(payloadBytes),
	}

	for _, handler := range handlers {
		go func(h EventHandler) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("事件处理器异常: %v", r)
				}
			}()
			h(event)
		}(handler)
	}

	go b.triggerWebhooks(eventType, event)
}

func (b *EventBus) LoadWebhooks() {
	webhooks, err := b.store.FindActiveWebhooks()
	if err != nil {
		return
	}
	b.mu.Lock()
	b.webhooks = webhooks
	b.mu.Unlock()
}

func (b *EventBus) triggerWebhooks(eventType string, event *model.Event) {
	b.mu.RLock()
	webhooks := b.webhooks
	b.mu.RUnlock()

	for _, wh := range webhooks {
		if !wh.IsActive {
			continue
		}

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

		go b.sendWebhook(wh, event)
	}
}

func (b *EventBus) sendWebhook(wh *model.Webhook, event *model.Event) {
	payload := map[string]interface{}{
		"event_type": event.Type,
		"task_id":    event.TaskID,
		"task_name":  event.TaskName,
		"payload":    event.Payload,
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(payload)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", wh.URL, strings.NewReader(string(data)))
	if err != nil {
		log.Printf("Webhook请求创建失败 [%s]: %v", wh.Name, err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Event-Type", event.Type)
	req.Header.Set("X-Webhook-Name", wh.Name)

	if wh.Secret != "" {
		req.Header.Set("X-Webhook-Signature", fmt.Sprintf("sha256=%s", wh.Secret))
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Webhook发送失败 [%s]: %v", wh.Name, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		b.store.UpdateWebhookTrigger(wh.ID)
		log.Printf("Webhook触发成功 [%s] -> %s", wh.Name, wh.URL)
	} else {
		log.Printf("Webhook响应异常 [%s]: HTTP %d", wh.Name, resp.StatusCode)
	}
}
