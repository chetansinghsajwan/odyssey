package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/logging"
)

// TestJSONUsesCloudLoggingNames checks that a JSON entry carries severity and message, with
// WARNING for a warning.
func TestJSONUsesCloudLoggingNames(t *testing.T) {
	var out bytes.Buffer

	logging.New(&out, slog.LevelInfo, logging.JSON).Warn("slow", "path", "/tasks")

	var entry map[string]any

	err := json.Unmarshal(out.Bytes(), &entry)
	if err != nil {
		t.Fatalf("the entry is not JSON: %v", err)
	}

	if entry["severity"] != "WARNING" || entry["message"] != "slow" || entry["path"] != "/tasks" {
		t.Errorf("entry = %v, want severity WARNING, message slow and path /tasks", entry)
	}
}

// TestLevelDropsLowerEntries checks that an entry below the level is not written.
func TestLevelDropsLowerEntries(t *testing.T) {
	var out bytes.Buffer

	logger := logging.New(&out, slog.LevelWarn, logging.Text)
	logger.Info("quiet")
	logger.Error("loud")

	if strings.Contains(out.String(), "quiet") || !strings.Contains(out.String(), "loud") {
		t.Errorf("output = %q, want only the error entry", out.String())
	}
}

// TestParseFormat checks the two formats, the empty default and a bad value.
func TestParseFormat(t *testing.T) {
	for raw, want := range map[string]logging.Format{"": logging.JSON, "json": logging.JSON, "text": logging.Text} {
		got, err := logging.ParseFormat(raw)
		if err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %v, %v, want %v", raw, got, err, want)
		}
	}

	_, err := logging.ParseFormat("xml")
	if err == nil {
		t.Error("ParseFormat(xml) succeeded, want an error")
	}
}
