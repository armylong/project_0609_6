package mail

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
)

type MailConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	UseTLS   bool   `json:"use_tls"`
}

type MailSender struct {
	config *MailConfig
}

func NewMailSender(cfg *MailConfig) *MailSender {
	return &MailSender{config: cfg}
}

func (s *MailSender) Send(to, subject, body string) error {
	if s.config == nil || s.config.Host == "" {
		return fmt.Errorf("邮件配置不完整")
	}

	from := s.config.From
	if from == "" {
		from = s.config.Username
	}

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/plain; charset=UTF-8"

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(body)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)

	if s.config.UseTLS {
		return s.sendTLS(addr, auth, from, to, []byte(msg.String()))
	}

	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}

func (s *MailSender) sendTLS(addr string, auth smtp.Auth, from, to string, msg []byte) error {
	tlsConfig := &tls.Config{
		ServerName: s.config.Host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS连接失败: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.config.Host)
	if err != nil {
		return fmt.Errorf("创建SMTP客户端失败: %w", err)
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP认证失败: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("发送数据失败: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("关闭写入失败: %w", err)
	}

	return client.Quit()
}

func (s *MailSender) SendHTML(to, subject, htmlBody string) error {
	if s.config == nil || s.config.Host == "" {
		return fmt.Errorf("邮件配置不完整")
	}

	from := s.config.From
	if from == "" {
		from = s.config.Username
	}

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(htmlBody)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)

	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}

func (s *MailSender) SendBatch(recipients []string, subject, body string) error {
	for _, to := range recipients {
		if err := s.Send(to, subject, body); err != nil {
			return fmt.Errorf("发送给 %s 失败: %w", to, err)
		}
	}
	return nil
}

func BuildTaskNotificationHTML(taskName, status, output string) string {
	color := "#27ae60"
	if status == "failed" {
		color = "#e74c3c"
	}

	return fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; padding: 20px;">
  <div style="max-width: 600px; margin: 0 auto; border: 1px solid #ddd; border-radius: 8px; overflow: hidden;">
    <div style="background-color: %s; color: white; padding: 16px 24px;">
      <h2 style="margin: 0;">任务执行通知</h2>
    </div>
    <div style="padding: 24px;">
      <p><strong>任务名称:</strong> %s</p>
      <p><strong>执行状态:</strong> <span style="color: %s;">%s</span></p>
      <p><strong>输出:</strong></p>
      <pre style="background: #f5f5f5; padding: 12px; border-radius: 4px; overflow-x: auto;">%s</pre>
    </div>
  </div>
</body>
</html>`, color, taskName, color, status, output)
}
