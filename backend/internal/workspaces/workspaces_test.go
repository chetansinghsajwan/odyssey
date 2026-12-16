package workspaces_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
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

// TestIsCurrencyCode checks the codes that are accepted and the ones that are refused.
func TestIsCurrencyCode(t *testing.T) {
	for _, code := range []string{"USD", "INR", "EUR"} {
		if !workspaces.IsCurrencyCode(code) {
			t.Errorf("IsCurrencyCode(%q) = false, want true", code)
		}
	}

	for _, code := range []string{"", "usd", "Usd", "US", "USDT", "US1", " USD", "USD\n"} {
		if workspaces.IsCurrencyCode(code) {
			t.Errorf("IsCurrencyCode(%q) = true, want false", code)
		}
	}
}

// TestWorkspaceCurrency checks that a new workspace and its Cash account start in US dollars, that
// the database default is the same, and that UpdateSettings changes the workspace only.
func TestWorkspaceCurrency(t *testing.T) {
	pool := testdb.Open(t)
	ctx := context.Background()
	store := workspaces.NewStore(pool)

	user, err := accounts.New(pool).SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Ada", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	list, err := store.ListForUser(ctx, user.ID)
	if err != nil || len(list) != 1 || list[0].CurrencyCode != "USD" {
		t.Fatalf("ListForUser = %+v, %v, want one workspace in USD", list, err)
	}

	workspaceID := list[0].ID

	var accountCurrency string

	err = pool.QueryRow(ctx, `SELECT currency_code FROM accounts WHERE workspace_id = $1`, workspaceID).Scan(&accountCurrency)
	if err != nil || accountCurrency != "USD" {
		t.Errorf("the Cash account = %q, %v, want USD", accountCurrency, err)
	}

	// A row that names no currency gets the column default, which is US dollars for new rows.
	var defaulted string

	err = pool.QueryRow(ctx, `INSERT INTO workspaces (name) VALUES ('Default') RETURNING currency_code`).Scan(&defaulted)
	if err != nil || defaulted != "USD" {
		t.Errorf("column default = %q, %v, want USD", defaulted, err)
	}

	_, err = pool.Exec(ctx, `UPDATE workspaces SET currency_code = 'usd' WHERE id = $1`, workspaceID)
	if err == nil {
		t.Error("the database accepted a lower-case currency code")
	}

	euro := "EUR"

	updated, err := store.UpdateSettings(ctx, workspaceID, &euro)
	if err != nil || updated.CurrencyCode != "EUR" || updated.ID != workspaceID || !updated.IsPersonal {
		t.Fatalf("UpdateSettings = %+v, %v, want the workspace in EUR", updated, err)
	}

	unchanged, err := store.UpdateSettings(ctx, workspaceID, nil)
	if err != nil || unchanged.CurrencyCode != "EUR" {
		t.Fatalf("UpdateSettings(nil) = %+v, %v, want EUR kept", unchanged, err)
	}

	// The change is a default for new rows only: the existing account keeps its currency.
	err = pool.QueryRow(ctx, `SELECT currency_code FROM accounts WHERE workspace_id = $1`, workspaceID).Scan(&accountCurrency)
	if err != nil || accountCurrency != "USD" {
		t.Errorf("the Cash account after the change = %q, %v, want USD", accountCurrency, err)
	}
}
