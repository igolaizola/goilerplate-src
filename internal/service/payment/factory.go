package payment

import (
	"github.com/igolaizola/goilerplate/internal/config"
	"github.com/igolaizola/goilerplate/internal/service"
)

func NewProvider(cfg *config.Config, subscriptions *service.SubscriptionService) (Provider, error) {
	return NewStripeProvider(cfg, subscriptions), nil
}
