package payment

import (
	"testing"

	"github.com/igolaizola/goilerplate/internal/config"
	"github.com/igolaizola/goilerplate/internal/model"
)

func TestNewProviderBuildsSelectedProvider(t *testing.T) {
	cfg := &config.Config{
		CreemAPIKey:        "creem_test_key",
		CreemWebhookSecret: "webhook-secret",
	}
	provider, err := NewProvider(cfg, nil)
	if err != nil {
		t.Fatalf("NewProvider() error = %v", err)
	}
	if provider.Name() != model.ProviderCreem {
		t.Fatalf("provider name = %q, want %q", provider.Name(), model.ProviderCreem)
	}
}
