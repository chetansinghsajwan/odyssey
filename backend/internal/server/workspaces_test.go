package server_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// listedCurrency returns the currency the workspace list shows for the member's workspace.
func listedCurrency(t *testing.T, fs financeServer, m member) string {
	t.Helper()

	list := decode[[]api.Workspace](t, wantStatus(t, "list workspaces", send(t, fs.handler, http.MethodGet, "/workspaces", "", m.token), http.StatusOK))
	if len(list) != 1 {
		t.Fatalf("workspaces = %+v, want one", list)
	}

	return list[0].CurrencyCode
}

// TestWorkspaceCurrency checks the workspace's currency: a new workspace is in US dollars, a
// member changes it, nobody else can, bad codes are refused, and the change sets the default of
// new accounts, budgets and reports without touching what exists.
func TestWorkspaceCurrency(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	stranger := signUpMember(t, fs.handler, uuid.NewString()+"@example.com")

	if got := listedCurrency(t, fs, m); got != "USD" {
		t.Fatalf("new workspace currency = %q, want USD", got)
	}

	updated := decode[api.Workspace](t, wantStatus(t, "update",
		send(t, fs.handler, http.MethodPatch, m.workspace, `{"currencyCode":"EUR"}`, m.token), http.StatusOK))
	if updated.CurrencyCode != "EUR" || !updated.IsPersonal || updated.Name != "Personal" {
		t.Errorf("updated = %+v, want the same workspace in EUR", updated)
	}

	if got := listedCurrency(t, fs, m); got != "EUR" {
		t.Errorf("listed currency = %q, want EUR", got)
	}

	kept := decode[api.Workspace](t, wantStatus(t, "empty update", send(t, fs.handler, http.MethodPatch, m.workspace, `{}`, m.token), http.StatusOK))
	if kept.CurrencyCode != "EUR" {
		t.Errorf("currency after an empty update = %q, want EUR kept", kept.CurrencyCode)
	}

	for _, code := range []string{"eur", "Eur", "EU", "EURO", "E1R", "", " EUR"} {
		wantMessage(t, "code "+code, send(t, fs.handler, http.MethodPatch, m.workspace, `{"currencyCode":"`+code+`"}`, m.token),
			http.StatusBadRequest, "currency code")
	}

	wantStatus(t, "stranger", send(t, fs.handler, http.MethodPatch, m.workspace, `{"currencyCode":"GBP"}`, stranger.token), http.StatusNotFound)
	wantStatus(t, "no token", send(t, fs.handler, http.MethodPatch, m.workspace, `{"currencyCode":"GBP"}`, ""), http.StatusUnauthorized)

	if got := listedCurrency(t, fs, m); got != "EUR" {
		t.Errorf("currency after the refused changes = %q, want EUR", got)
	}

	// New accounts, budgets and reports use the workspace's currency, unless they name one.
	account := decode[api.Account](t, wantStatus(t, "account", send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"Euro bank","kind":"bank"}`, m.token), http.StatusCreated))
	if account.CurrencyCode != "EUR" {
		t.Errorf("account currency = %q, want the workspace's EUR", account.CurrencyCode)
	}

	pound := decode[api.Account](t, wantStatus(t, "pound account", send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"Pound bank","kind":"bank","currencyCode":"GBP"}`, m.token), http.StatusCreated))
	if pound.CurrencyCode != "GBP" {
		t.Errorf("account currency = %q, want the named GBP", pound.CurrencyCode)
	}

	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]
	if cash.Name != "Cash" || cash.CurrencyCode != "USD" {
		t.Errorf("the Cash account = %+v, want it unchanged in USD", cash)
	}

	food := decode[[]api.Category](t, send(t, fs.handler, http.MethodGet, m.workspace+"/categories", "", m.token))[1]
	budgetPath := m.workspace + "/budgets/" + food.Id.String()

	budget := decode[api.Budget](t, wantStatus(t, "budget", send(t, fs.handler, http.MethodPut, budgetPath, `{"amountMinor":5000}`, m.token), http.StatusOK))
	if budget.CurrencyCode != "EUR" {
		t.Errorf("budget currency = %q, want the workspace's EUR", budget.CurrencyCode)
	}

	budget = decode[api.Budget](t, wantStatus(t, "budget in yen", send(t, fs.handler, http.MethodPut, budgetPath, `{"amountMinor":5000,"currencyCode":"JPY"}`, m.token), http.StatusOK))
	if budget.CurrencyCode != "JPY" {
		t.Errorf("budget currency = %q, want the named JPY", budget.CurrencyCode)
	}

	wantMessage(t, "bad budget currency", send(t, fs.handler, http.MethodPut, budgetPath, `{"amountMinor":5000,"currencyCode":"YEN1"}`, m.token),
		http.StatusBadRequest, "currency code")

	reportPath := m.workspace + "/finance/report?from=2026-12-01&to=2026-12-02&granularity=day"

	report := decode[api.FinanceReport](t, wantStatus(t, "report", send(t, fs.handler, http.MethodGet, reportPath, "", m.token), http.StatusOK))
	if report.CurrencyCode != "EUR" {
		t.Errorf("report currency = %q, want the workspace's EUR", report.CurrencyCode)
	}

	report = decode[api.FinanceReport](t, wantStatus(t, "report in dollars", send(t, fs.handler, http.MethodGet, reportPath+"&currencyCode=USD", "", m.token), http.StatusOK))
	if report.CurrencyCode != "USD" {
		t.Errorf("report currency = %q, want the named USD", report.CurrencyCode)
	}
}
