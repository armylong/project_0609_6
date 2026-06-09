package notification

import (
	"fmt"
	"log"
	"sync"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type NotificationManager struct {
	store   *store.Store
	channels []NotificationChannel
	mu      sync.Mutex
}

type NotificationChannel interface {
	Send(notification *model.Notification) error
	Name() string
}

func NewNotificationManager(store *store.Store) *NotificationManager {
	return &NotificationManager{
		store: store,
	}
}

func (m *NotificationManager) AddChannel(channel NotificationChannel) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.channels = append(m.channels, channel)
}

func (m *NotificationManager) Notify(taskID int64, taskName, nType, title, content string) {
	notification := model.NewNotification(taskID, taskName, nType, title, content)

	if _, err := m.store.SaveNotification(notification); err != nil {
		log.Printf("保存通知失败: %v", err)
	}

	m.mu.Lock()
	channels := make([]NotificationChannel, len(m.channels))
	copy(channels, m.channels)
	m.mu.Unlock()

	for _, ch := range channels {
		if err := ch.Send(notification); err != nil {
			log.Printf("发送通知到 %s 失败: %v", ch.Name(), err)
		}
	}
}

func (m *NotificationManager) NotifyTaskSuccess(taskID int64, taskName string, duration int64) {
	m.Notify(taskID, taskName, "success", "任务执行成功",
		fmt.Sprintf("任务 %s 执行成功，耗时 %d 秒", taskName, duration))
}

func (m *NotificationManager) NotifyTaskFailure(taskID int64, taskName, errMsg string, retryCount int) {
	m.Notify(taskID, taskName, "failure", "任务执行失败",
		fmt.Sprintf("任务 %s 执行失败（重试%d次）: %s", taskName, retryCount, errMsg))
}

func (m *NotificationManager) NotifyTaskTimeout(taskID int64, taskName string, timeout int) {
	m.Notify(taskID, taskName, "timeout", "任务执行超时",
		fmt.Sprintf("任务 %s 执行超时（%d秒）", taskName, timeout))
}

func (m *NotificationManager) NotifyTaskStuck(taskID int64, taskName string) {
	m.Notify(taskID, taskName, "stuck", "任务可能卡住",
		fmt.Sprintf("任务 %s 超过24小时未执行", taskName))
}

type LogChannel struct{}

func NewLogChannel() *LogChannel {
	return &LogChannel{}
}

func (c *LogChannel) Send(n *model.Notification) error {
	log.Printf("[通知][%s] %s: %s", n.Type, n.Title, n.Content)
	return nil
}

func (c *LogChannel) Name() string {
	return "log"
}

type WebhookChannel struct {
	URL     string
	Headers map[string]string
}

func NewWebhookChannel(url string, headers map[string]string) *WebhookChannel {
	return &WebhookChannel{URL: url, Headers: headers}
}

func (c *WebhookChannel) Send(n *model.Notification) error {
	log.Printf("[Webhook] 发送通知到 %s: %s", c.URL, n.Title)
	return nil
}

func (c *WebhookChannel) Name() string {
	return "webhook"
}

type EmailChannel struct {
	SMTPHost string
	SMTPPort int
	From     string
	To       []string
}

func NewEmailChannel(smtpHost string, smtpPort int, from string, to []string) *EmailChannel {
	return &EmailChannel{SMTPHost: smtpHost, SMTPPort: smtpPort, From: from, To: to}
}

func (c *EmailChannel) Send(n *model.Notification) error {
	log.Printf("[Email] 发送邮件到 %v: %s", c.To, n.Title)
	return nil
}

func (c *EmailChannel) Name() string {
	return "email"
}
