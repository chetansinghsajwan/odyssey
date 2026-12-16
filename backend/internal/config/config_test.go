package config_test

import (
	"slices"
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

// loadWithEnv loads the config with the two required settings and the extra ones given.
func loadWithEnv(t *testing.T, extra map[string]string) (config.Config, error) {
	t.Helper()

	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://localhost/odyssey")
	t.Setenv("POOL_MAX_CONNS", "")
	t.Setenv("CORS_ORIGINS", "")
	t.Setenv("TRUSTED_PROXY", "")

	for key, value := range extra {
		t.Setenv(key, value)
	}

	return config.Load()
}

// TestLoadDefaults checks the pool size, the CORS list and the proxy flag without any setting.
func TestLoadDefaults(t *testing.T) {
	cfg, err := loadWithEnv(t, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.PoolMaxConns < 10 || cfg.TrustedProxy || len(cfg.CORSOrigins) != 3 {
		t.Errorf("Load = %+v, want a pool of 10 or more, no trusted proxy and the 3 Tauri origins", cfg)
	}
}

// TestLoadSettings checks that the three new settings are read and cleaned.
func TestLoadSettings(t *testing.T) {
	cfg, err := loadWithEnv(t, map[string]string{
		"POOL_MAX_CONNS": "25",
		"CORS_ORIGINS":   " https://app.example.com/, ,http://localhost:5173",
		"TRUSTED_PROXY":  "true",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := []string{
		"tauri://localhost", "http://tauri.localhost", "https://tauri.localhost",
		"https://app.example.com", "http://localhost:5173",
	}

	if cfg.PoolMaxConns != 25 || !cfg.TrustedProxy || !slices.Equal(cfg.CORSOrigins, want) {
		t.Errorf("Load = %+v, want 25 conns, a trusted proxy and origins %v", cfg, want)
	}
}

// TestLoadRejectsBadSettings checks the values the server refuses to start on.
func TestLoadRejectsBadSettings(t *testing.T) {
	cases := map[string]map[string]string{
		"zero pool":     {"POOL_MAX_CONNS": "0"},
		"text pool":     {"POOL_MAX_CONNS": "many"},
		"wildcard CORS": {"CORS_ORIGINS": "*"},
		"bad proxy":     {"TRUSTED_PROXY": "maybe"},
	}

	for name, env := range cases {
		_, err := loadWithEnv(t, env)
		if err == nil {
			t.Errorf("%s: Load succeeded, want an error", name)
		}
	}
}
