package mailer

import "github.com/igolaizola/goilerplate/internal/config"

func NewProvider(cfg *config.Config) (Mailer, error) {
	return NewSMTPMailer(SMTPConfig{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword, TLS: cfg.SMTPTLS, From: cfg.EmailFrom,
	})
}
