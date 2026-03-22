package service

import (
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
)

// EmailSender 统一封装验证码邮件发送能力。
type EmailSender interface {
	SendCode(email string, scene string, code string) error
}

type logEmailSender struct{}

type smtpEmailSender struct {
	addr string
	auth smtp.Auth
	from string
}

func NewEmailSender(cfg EmailConfig) EmailSender {
	if strings.TrimSpace(cfg.SMTPHost) == "" || strings.TrimSpace(cfg.FromAddress) == "" {
		return &logEmailSender{}
	}

	addr := fmt.Sprintf("%s:%d", strings.TrimSpace(cfg.SMTPHost), cfg.SMTPPort)
	var auth smtp.Auth
	if strings.TrimSpace(cfg.SMTPUsername) != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPHost)
	}

	return &smtpEmailSender{
		addr: addr,
		auth: auth,
		from: strings.TrimSpace(cfg.FromAddress),
	}
}

func (s *logEmailSender) SendCode(email string, scene string, code string) error {
	// 开发模式下直接输出验证码，避免本地没有 SMTP 时整条链路无法验证。
	slog.Info("send email code", "email", email, "scene", scene, "code", code)
	return nil
}

func (s *smtpEmailSender) SendCode(email string, scene string, code string) error {
	// 邮件正文保持简单，当前阶段只承载验证码通知。
	body := fmt.Sprintf("To: %s\r\nSubject: CowDisk verification code\r\n\r\nScene: %s\r\nCode: %s\r\n", email, scene, code)
	return smtp.SendMail(s.addr, s.auth, s.from, []string{email}, []byte(body))
}

