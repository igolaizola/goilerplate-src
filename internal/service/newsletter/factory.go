package newsletter

import "github.com/igolaizola/goilerplate/internal/config"

func NewProvider(cfg *config.Config, repository LocalRepository) (Subscriber, error) {
	if cfg.ResendAudienceID != "" {
		return NewResendSubscriber(cfg.ResendAPIKey, cfg.ResendAudienceID), nil
	}
	return NewLocalSubscriber(repository), nil
}
