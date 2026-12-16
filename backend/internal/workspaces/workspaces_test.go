package workspaces_test

import (
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// TestValidateTimeZone checks the names that are accepted and the ones that are refused.
func TestValidateTimeZone(t *testing.T) {
	good := map[string]string{"": "UTC", "UTC": "UTC", "Asia/Kolkata": "Asia/Kolkata"}

	for name, want := range good {
		got, err := workspaces.ValidateTimeZone(name)
		if err != nil || got != want {
			t.Errorf("ValidateTimeZone(%q) = %q, %v, want %q", name, got, err, want)
		}
	}

	for _, name := range []string{"Local", "Mars/Olympus", "../etc/passwd"} {
		_, err := workspaces.ValidateTimeZone(name)
		if err == nil {
			t.Errorf("ValidateTimeZone(%q) succeeded, want an error", name)
		}
	}
}
