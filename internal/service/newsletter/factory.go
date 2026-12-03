package newsletter

import "github.com/igolaizola/goilerplate/internal/config"

func NewProvider(cfg *config.Config, repository LocalRepository) (Subscriber, error) {
	return NewLocalSubscriber(repository), nil
}
