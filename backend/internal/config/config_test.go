package config_test

import (
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/config"
)

// TestLoadReceiptsDir checks that RECEIPTS_DIR is read and that it defaults to .dev/receipts.
func TestLoadReceiptsDir(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://localhost/odyssey")

	t.Setenv("RECEIPTS_DIR", "")

	cfg, err := config.Load()
	if err != nil || cfg.ReceiptsDir != ".dev/receipts" {
		t.Fatalf("Load = %q, %v, want the default .dev/receipts", cfg.ReceiptsDir, err)
	}

	t.Setenv("RECEIPTS_DIR", "/var/receipts")

	cfg, err = config.Load()
	if err != nil || cfg.ReceiptsDir != "/var/receipts" {
		t.Fatalf("Load = %q, %v, want /var/receipts", cfg.ReceiptsDir, err)
	}
}
