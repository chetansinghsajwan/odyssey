package config_test

import (
	"log/slog"
	"slices"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/config"
	"github.com/chetansinghsajwan/odyssey/backend/internal/logging"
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
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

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

// TestLoadLogging checks the defaults of LOG_LEVEL and LOG_FORMAT, a valid pair and a bad value.
func TestLoadLogging(t *testing.T) {
	cfg, err := loadWithEnv(t, map[string]string{"LOG_LEVEL": "", "LOG_FORMAT": ""})
	if err != nil || cfg.LogLevel != slog.LevelInfo || cfg.LogFormat != logging.JSON {
		t.Fatalf("Load = %v, %v, %v, want info and JSON", cfg.LogLevel, cfg.LogFormat, err)
	}

	cfg, err = loadWithEnv(t, map[string]string{"LOG_LEVEL": "debug", "LOG_FORMAT": "text"})
	if err != nil || cfg.LogLevel != slog.LevelDebug || cfg.LogFormat != logging.Text {
		t.Fatalf("Load = %v, %v, %v, want debug and text", cfg.LogLevel, cfg.LogFormat, err)
	}

	for _, bad := range []map[string]string{{"LOG_LEVEL": "loud"}, {"LOG_FORMAT": "xml"}} {
		_, err = loadWithEnv(t, bad)
		if err == nil {
			t.Errorf("Load with %v succeeded, want an error", bad)
		}
	}
}

// TestLoadObjectStorage checks that the bucket settings are read together, that no bucket means
// the disk store, and that a bucket without the rest of its settings fails.
func TestLoadObjectStorage(t *testing.T) {
	storage := map[string]string{
		"RECEIPTS_BUCKET":       "receipts",
		"AWS_ENDPOINT_URL_S3":   "https://br-x.storage.c-2.us-east-2.aws.neon.tech",
		"AWS_REGION":            "us-east-2",
		"AWS_ACCESS_KEY_ID":     "id",
		"AWS_SECRET_ACCESS_KEY": "secret",
	}

	cfg, err := loadWithEnv(t, map[string]string{"RECEIPTS_BUCKET": ""})
	if err != nil || cfg.ObjectStorage != nil {
		t.Fatalf("Load without a bucket = %+v, %v, want no object storage", cfg.ObjectStorage, err)
	}

	cfg, err = loadWithEnv(t, storage)
	if err != nil || cfg.ObjectStorage == nil || cfg.ObjectStorage.Bucket != "receipts" || cfg.ObjectStorage.Region != "us-east-2" {
		t.Fatalf("Load = %+v, %v, want the bucket settings", cfg.ObjectStorage, err)
	}

	for name := range storage {
		if name == "RECEIPTS_BUCKET" {
			continue
		}

		without := map[string]string{}
		for key, value := range storage {
			without[key] = value
		}

		without[name] = ""

		_, err = loadWithEnv(t, without)
		if err == nil {
			t.Errorf("Load without %s succeeded, want an error", name)
		}
	}
}
