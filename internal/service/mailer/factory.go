package mailer

import "github.com/igolaizola/goilerplate/internal/config"

func NewProvider(cfg *config.Config) (Mailer, error) {
	return NewResendMailer(cfg.ResendAPIKey, cfg.EmailFrom, cfg.ResendBaseURL)
}
