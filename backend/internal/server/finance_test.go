package server_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// financeServer is a handler with the finance routes, and the directory its receipts go to.
type financeServer struct {
	// handler serves the API.
	handler http.Handler

	// email is a fresh email no other test uses.
	email string

	// receiptDir is where the receipt files are written.
	receiptDir string

	// pool is the test database, for the setup that has no route.
	pool *pgxpool.Pool
}

// useCurrency sets the currency of the member's workspace and of its accounts. A workspace made
// now starts in US dollars, and the tests that count in rupees say so with this.
func (fs financeServer) useCurrency(t *testing.T, m member, currencyCode string) {
	t.Helper()

	id, err := uuid.Parse(strings.TrimPrefix(m.workspace, "/workspaces/"))
	if err != nil {
		t.Fatalf("read the workspace ID from %q: %v", m.workspace, err)
	}

	testdb.UseCurrency(t, fs.pool, id, currencyCode)
}

// newFinanceServer returns a handler backed by the test database with a receipt store in a
// temporary directory.
func newFinanceServer(t *testing.T) financeServer {
	t.Helper()

	pool := testdb.Open(t)
	dir := t.TempDir()

	store, err := receipts.NewDiskStore(dir)
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}

	handler := server.New(server.Dependencies{
		Database:   pool,
		Accounts:   accounts.New(pool),
		Workspaces: workspaces.NewStore(pool),
		Tasks:      tasks.New(pool),
		Finance:    finance.New(pool, store),
		Projects:   projects.New(pool),
	})

	return financeServer{handler: handler, email: uuid.NewString() + "@example.com", receiptDir: dir, pool: pool}
}

// sendFile sends a request with a raw body and the given content type.
func sendFile(t *testing.T, handler http.Handler, method, path string, body []byte, contentType, token string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Authorization", "Bearer "+token)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

// wantStatus checks a response status and returns the response for chaining.
func wantStatus(t *testing.T, label string, response *httptest.ResponseRecorder, status int) *httptest.ResponseRecorder {
	t.Helper()

	if response.Code != status {
		t.Fatalf("%s = %d, want %d (body %q)", label, response.Code, status, response.Body.String())
	}

	return response
}

// wantMessage checks that an error response carries a readable message with the given text.
func wantMessage(t *testing.T, label string, response *httptest.ResponseRecorder, status int, contains string) {
	t.Helper()

	wantStatus(t, label, response, status)

	message := decode[api.Error](t, response).Message
	if !strings.Contains(message, contains) {
		t.Errorf("%s message = %q, want it to contain %q", label, message, contains)
	}
}

// The smallest files the type sniffer recognises.
var (
	pdfFile = []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	pngFile = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")
)

// TestFinanceAccountsAndCategories checks the presets and the account and category routes.
func TestFinanceAccountsAndCategories(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	fs.useCurrency(t, m, "INR")

	cats := decode[[]api.Category](t, wantStatus(t, "list categories", send(t, fs.handler, http.MethodGet, m.workspace+"/categories", "", m.token), http.StatusOK))
	if len(cats) != 7 || cats[0].Name != "Housing" || cats[0].ColorIndex != 1 || cats[6].Name != "Income" || cats[6].ColorIndex != 3 {
		t.Fatalf("categories = %+v, want the seven presets", cats)
	}

	accountList := decode[[]api.Account](t, wantStatus(t, "list accounts", send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token), http.StatusOK))
	if len(accountList) != 1 || accountList[0].Name != "Cash" || accountList[0].Kind != api.Cash || accountList[0].CurrencyCode != "INR" {
		t.Fatalf("accounts = %+v, want Cash", accountList)
	}

	created := decode[api.Account](t, wantStatus(t, "create account",
		send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"HDFC","kind":"bank"}`, m.token), http.StatusCreated))
	if created.CurrencyCode != "INR" {
		t.Errorf("currency = %s, want the INR default", created.CurrencyCode)
	}

	wantMessage(t, "duplicate account", send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"hdfc","kind":"bank"}`, m.token),
		http.StatusConflict, "already exists")
	wantMessage(t, "bad account kind", send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"X","kind":"piggy"}`, m.token),
		http.StatusBadRequest, "kind")

	wantStatus(t, "rename account", send(t, fs.handler, http.MethodPut, m.workspace+"/accounts/"+created.Id.String(),
		`{"name":"HDFC Savings","kind":"bank","currencyCode":"INR"}`, m.token), http.StatusOK)

	wantStatus(t, "unknown account", send(t, fs.handler, http.MethodPut, m.workspace+"/accounts/"+uuid.NewString(),
		`{"name":"X","kind":"bank"}`, m.token), http.StatusNotFound)

	wantStatus(t, "delete account", send(t, fs.handler, http.MethodDelete, m.workspace+"/accounts/"+created.Id.String(), "", m.token), http.StatusNoContent)

	category := decode[api.Category](t, wantStatus(t, "create category",
		send(t, fs.handler, http.MethodPost, m.workspace+"/categories", `{"name":"Pets","colorIndex":4}`, m.token), http.StatusCreated))

	wantMessage(t, "bad color", send(t, fs.handler, http.MethodPost, m.workspace+"/categories", `{"name":"Odd","colorIndex":9}`, m.token),
		http.StatusBadRequest, "color")

	wantStatus(t, "update category", send(t, fs.handler, http.MethodPut, m.workspace+"/categories/"+category.Id.String(),
		`{"name":"Pet care","colorIndex":2}`, m.token), http.StatusOK)

	wantStatus(t, "delete category", send(t, fs.handler, http.MethodDelete, m.workspace+"/categories/"+category.Id.String(), "", m.token), http.StatusNoContent)
	wantStatus(t, "delete category again", send(t, fs.handler, http.MethodDelete, m.workspace+"/categories/"+category.Id.String(), "", m.token), http.StatusNotFound)
}

// TestFinanceTransactionsFlow walks the transaction routes: validation, filters, a transfer, the
// account-in-use conflict and the category delete effect.
func TestFinanceTransactionsFlow(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	fs.useCurrency(t, m, "INR")

	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]
	cats := map[string]uuid.UUID{}

	for _, category := range decode[[]api.Category](t, send(t, fs.handler, http.MethodGet, m.workspace+"/categories", "", m.token)) {
		cats[category.Name] = category.Id
	}

	tag := decode[api.Tag](t, wantStatus(t, "create tag", send(t, fs.handler, http.MethodPost, m.workspace+"/tags", `{"name":"trip"}`, m.token), http.StatusCreated))

	body := `{"kind":"expense","amountMinor":45050,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() +
		`","categoryId":"` + cats["Groceries"].String() + `","payee":"BigBasket","tagIds":["` + tag.Id.String() + `"]}`

	transaction := decode[api.Transaction](t, wantStatus(t, "create", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token), http.StatusCreated))
	if transaction.AmountMinor != 45050 || transaction.OccurredOn.Format("2006-01-02") != "2026-12-10" ||
		transaction.CurrencyCode != "INR" || len(transaction.TagIds) != 1 || transaction.Receipt != nil {
		t.Fatalf("created = %+v", transaction)
	}

	for label, invalid := range map[string]string{
		"zero amount":      `{"kind":"expense","amountMinor":0,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `"}`,
		"transfer no to":   `{"kind":"transfer","amountMinor":5,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `"}`,
		"unknown account":  `{"kind":"expense","amountMinor":5,"occurredOn":"2026-12-10","accountId":"` + uuid.NewString() + `"}`,
		"unknown category": `{"kind":"expense","amountMinor":5,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `","categoryId":"` + uuid.NewString() + `"}`,
	} {
		response := wantStatus(t, label, send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", invalid, m.token), http.StatusBadRequest)
		if decode[api.Error](t, response).Message == "" {
			t.Errorf("%s: empty error message", label)
		}
	}

	bank := decode[api.Account](t, send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"Bank","kind":"bank"}`, m.token))

	transfer := `{"kind":"transfer","amountMinor":100000,"occurredOn":"2026-12-11","accountId":"` + cash.Id.String() + `","toAccountId":"` + bank.Id.String() + `"}`
	wantStatus(t, "transfer", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", transfer, m.token), http.StatusCreated)

	query := func(raw string) []api.Transaction {
		t.Helper()

		return decode[[]api.Transaction](t, wantStatus(t, "list "+raw, send(t, fs.handler, http.MethodGet, m.workspace+"/transactions?"+withRange(raw), "", m.token), http.StatusOK))
	}

	if all := query(""); len(all) != 2 || all[0].Kind != "transfer" {
		t.Fatalf("list = %+v, want the transfer first (newest date)", all)
	}

	if got := query("accountId=" + bank.Id.String()); len(got) != 1 || got[0].Kind != "transfer" {
		t.Errorf("by target account = %+v, want the transfer", got)
	}

	filters := map[string]int{
		"kind=expense": 1,
		"categoryId=" + cats["Groceries"].String(): 1,
		"tagId=" + tag.Id.String():                 1,
		"search=" + url.QueryEscape("bigbasket"):   1,
		"from=2026-12-11":                          1,
		"to=2026-12-10":                            1,
		"search=nothing":                           0,
	}

	for raw, want := range filters {
		if got := query(raw); len(got) != want {
			t.Errorf("filter %s = %d rows, want %d", raw, len(got), want)
		}
	}

	wantStatus(t, "bad kind filter", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions?"+withRange("kind=gift"), "", m.token), http.StatusBadRequest)
	wantStatus(t, "no range", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions", "", m.token), http.StatusBadRequest)
	wantStatus(t, "backwards range", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions?from=2026-12-02&to=2026-12-01", "", m.token), http.StatusBadRequest)

	// An account that transactions use cannot be removed.
	wantMessage(t, "delete used account", send(t, fs.handler, http.MethodDelete, m.workspace+"/accounts/"+cash.Id.String(), "", m.token),
		http.StatusConflict, "transactions")

	// Deleting the category leaves the transaction uncategorized.
	wantStatus(t, "delete category", send(t, fs.handler, http.MethodDelete, m.workspace+"/categories/"+cats["Groceries"].String(), "", m.token), http.StatusNoContent)

	got := decode[api.Transaction](t, wantStatus(t, "get", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions/"+transaction.Id.String(), "", m.token), http.StatusOK))
	if got.CategoryId != nil {
		t.Errorf("category = %v, want none after the category was deleted", got.CategoryId)
	}

	updateBody := `{"kind":"income","amountMinor":50000,"occurredOn":"2026-12-12","accountId":"` + cash.Id.String() + `"}`
	updated := decode[api.Transaction](t, wantStatus(t, "update", send(t, fs.handler, http.MethodPut, m.workspace+"/transactions/"+transaction.Id.String(), updateBody, m.token), http.StatusOK))

	if updated.Kind != "income" || len(updated.TagIds) != 0 {
		t.Errorf("updated = %+v", updated)
	}

	wantStatus(t, "delete", send(t, fs.handler, http.MethodDelete, m.workspace+"/transactions/"+transaction.Id.String(), "", m.token), http.StatusNoContent)
	wantStatus(t, "get deleted", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions/"+transaction.Id.String(), "", m.token), http.StatusNotFound)
}

// TestFinanceIsolationAndAuth checks that another member's workspace answers 404 on every
// finance route, and that a request with no token answers 401.
func TestFinanceIsolationAndAuth(t *testing.T) {
	fs := newFinanceServer(t)
	owner := signUpMember(t, fs.handler, fs.email)
	stranger := signUpMember(t, fs.handler, uuid.NewString()+"@example.com")

	routes := []struct{ method, path string }{
		{http.MethodGet, "/accounts"},
		{http.MethodGet, "/categories"},
		{http.MethodGet, "/transactions?from=2026-12-01&to=2026-12-02"},
		{http.MethodGet, "/recurring"},
		{http.MethodGet, "/budgets"},
		{http.MethodGet, "/finance/report?from=2026-12-01&to=2026-12-02&granularity=day"},
		{http.MethodGet, "/transactions/" + uuid.NewString() + "/receipt"},
	}

	for _, route := range routes {
		wantStatus(t, "stranger "+route.path, send(t, fs.handler, route.method, owner.workspace+route.path, "", stranger.token), http.StatusNotFound)
		wantStatus(t, "no token "+route.path, send(t, fs.handler, route.method, owner.workspace+route.path, "", ""), http.StatusUnauthorized)
	}

	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, owner.workspace+"/accounts", "", owner.token))[0]
	body := `{"kind":"expense","amountMinor":5,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `"}`
	created := decode[api.Transaction](t, send(t, fs.handler, http.MethodPost, owner.workspace+"/transactions", body, owner.token))

	// The stranger's own workspace cannot reach the owner's rows by ID.
	wantStatus(t, "stranger get", send(t, fs.handler, http.MethodGet, stranger.workspace+"/transactions/"+created.Id.String(), "", stranger.token), http.StatusNotFound)
	wantStatus(t, "stranger delete", send(t, fs.handler, http.MethodDelete, stranger.workspace+"/transactions/"+created.Id.String(), "", stranger.token), http.StatusNotFound)
	wantStatus(t, "stranger delete account", send(t, fs.handler, http.MethodDelete, stranger.workspace+"/accounts/"+cash.Id.String(), "", stranger.token), http.StatusNotFound)
	wantStatus(t, "stranger put budget", send(t, fs.handler, http.MethodPut, stranger.workspace+"/budgets/"+uuid.NewString(), `{"amountMinor":5}`, stranger.token), http.StatusNotFound)
}

// withRange adds a date range that covers every date the tests use to a list query, unless the
// query has its own from or to. The list needs both.
func withRange(raw string) string {
	values, err := url.ParseQuery(raw)
	if err != nil {
		panic(err)
	}

	if !values.Has("from") {
		values.Set("from", "2000-01-01")
	}

	if !values.Has("to") {
		values.Set("to", "2100-01-01")
	}

	return values.Encode()
}

// TestFinanceRecurringFlow checks create with repeat, list, confirm with and without a body, skip
// and stop through the API.
func TestFinanceRecurringFlow(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]

	body := `{"kind":"expense","amountMinor":1500000,"occurredOn":"2027-01-31","accountId":"` + cash.Id.String() + `","payee":"Landlord","repeat":"monthly"}`
	created := decode[api.Transaction](t, wantStatus(t, "create", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token), http.StatusCreated))

	if created.RecurringRuleId == nil {
		t.Fatal("transaction has no rule")
	}

	rules := decode[[]api.RecurringRule](t, wantStatus(t, "list", send(t, fs.handler, http.MethodGet, m.workspace+"/recurring", "", m.token), http.StatusOK))
	if len(rules) != 1 || rules[0].NextDueOn.Format("2006-01-02") != "2027-02-28" || rules[0].Frequency != api.Monthly {
		t.Fatalf("rules = %+v, want one monthly rule due 28 February", rules)
	}

	path := m.workspace + "/recurring/" + rules[0].Id.String()

	// No body at all: the rule's own date and amount.
	confirmed := decode[api.Transaction](t, wantStatus(t, "confirm", send(t, fs.handler, http.MethodPost, path+"/confirm", "", m.token), http.StatusCreated))
	if confirmed.OccurredOn.Format("2006-01-02") != "2027-02-28" || confirmed.AmountMinor != 1500000 ||
		confirmed.RecurringRuleId == nil || *confirmed.RecurringRuleId != rules[0].Id {
		t.Errorf("confirmed = %+v", confirmed)
	}

	override := decode[api.Transaction](t, wantStatus(t, "confirm with changes",
		send(t, fs.handler, http.MethodPost, path+"/confirm", `{"occurredOn":"2027-04-02","amountMinor":1600000}`, m.token), http.StatusCreated))
	if override.OccurredOn.Format("2006-01-02") != "2027-04-02" || override.AmountMinor != 1600000 {
		t.Errorf("override = %+v", override)
	}

	skipped := decode[api.RecurringRule](t, wantStatus(t, "skip", send(t, fs.handler, http.MethodPost, path+"/skip", "", m.token), http.StatusOK))
	if skipped.NextDueOn.Format("2006-01-02") != "2027-05-31" {
		t.Errorf("after skip = %s, want 31 May 2027 (28 Feb confirmed, 31 Mar confirmed, 30 Apr skipped)", skipped.NextDueOn.Format("2006-01-02"))
	}

	wantStatus(t, "stop", send(t, fs.handler, http.MethodDelete, path, "", m.token), http.StatusNoContent)
	wantStatus(t, "confirm stopped", send(t, fs.handler, http.MethodPost, path+"/confirm", "", m.token), http.StatusNotFound)
	wantStatus(t, "skip stopped", send(t, fs.handler, http.MethodPost, path+"/skip", "", m.token), http.StatusNotFound)
}

// TestFinanceBudgetsAndReport checks the budget routes and the report buckets through the API.
func TestFinanceBudgetsAndReport(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	fs.useCurrency(t, m, "INR")
	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]
	food := decode[[]api.Category](t, send(t, fs.handler, http.MethodGet, m.workspace+"/categories", "", m.token))[1]

	budget := decode[api.Budget](t, wantStatus(t, "put budget", send(t, fs.handler, http.MethodPut, m.workspace+"/budgets/"+food.Id.String(), `{"amountMinor":500000}`, m.token), http.StatusOK))
	if budget.CurrencyCode != "INR" || budget.AmountMinor != 500000 {
		t.Errorf("budget = %+v", budget)
	}

	wantStatus(t, "put budget again", send(t, fs.handler, http.MethodPut, m.workspace+"/budgets/"+food.Id.String(), `{"amountMinor":600000}`, m.token), http.StatusOK)

	budgets := decode[[]api.Budget](t, send(t, fs.handler, http.MethodGet, m.workspace+"/budgets", "", m.token))
	if len(budgets) != 1 || budgets[0].AmountMinor != 600000 {
		t.Errorf("budgets = %+v, want one of 600000", budgets)
	}

	wantStatus(t, "bad budget", send(t, fs.handler, http.MethodPut, m.workspace+"/budgets/"+food.Id.String(), `{"amountMinor":0}`, m.token), http.StatusBadRequest)
	wantStatus(t, "delete budget", send(t, fs.handler, http.MethodDelete, m.workspace+"/budgets/"+food.Id.String(), "", m.token), http.StatusNoContent)
	wantStatus(t, "delete budget again", send(t, fs.handler, http.MethodDelete, m.workspace+"/budgets/"+food.Id.String(), "", m.token), http.StatusNotFound)

	for _, body := range []string{
		`{"kind":"expense","amountMinor":30000,"occurredOn":"2026-12-01","accountId":"` + cash.Id.String() + `","categoryId":"` + food.Id.String() + `"}`,
		`{"kind":"income","amountMinor":900000,"occurredOn":"2026-12-03","accountId":"` + cash.Id.String() + `"}`,
	} {
		wantStatus(t, "add", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token), http.StatusCreated)
	}

	report := decode[api.FinanceReport](t, wantStatus(t, "report", send(t, fs.handler, http.MethodGet,
		m.workspace+"/finance/report?from=2026-12-01&to=2026-12-04&granularity=day", "", m.token), http.StatusOK))

	if report.CurrencyCode != "INR" || len(report.Buckets) != 4 {
		t.Fatalf("report = %+v, want INR with 4 buckets", report)
	}

	first, third := report.Buckets[0], report.Buckets[2]
	if first.ExpenseMinor != 30000 || len(first.ExpenseByCategory) != 1 || first.ExpenseByCategory[0].CategoryId == nil ||
		third.IncomeMinor != 900000 || report.Buckets[1].ExpenseByCategory == nil {
		t.Errorf("buckets = %+v", report.Buckets)
	}

	monthly := decode[api.FinanceReport](t, wantStatus(t, "monthly report", send(t, fs.handler, http.MethodGet,
		m.workspace+"/finance/report?from=2026-11-10&to=2027-01-05&granularity=month&currencyCode=INR", "", m.token), http.StatusOK))
	if len(monthly.Buckets) != 3 || monthly.Buckets[1].Start.Format("2006-01-02") != "2026-12-01" || monthly.Buckets[1].IncomeMinor != 900000 {
		t.Errorf("monthly = %+v", monthly.Buckets)
	}

	wantMessage(t, "long day range", send(t, fs.handler, http.MethodGet,
		m.workspace+"/finance/report?from=2026-01-01&to=2027-06-01&granularity=day", "", m.token), http.StatusBadRequest, "366")
	wantMessage(t, "long month range", send(t, fs.handler, http.MethodGet,
		m.workspace+"/finance/report?from=2020-01-01&to=2027-06-01&granularity=month", "", m.token), http.StatusBadRequest, "60")
	wantStatus(t, "missing granularity", send(t, fs.handler, http.MethodGet,
		m.workspace+"/finance/report?from=2026-01-01&to=2026-01-02", "", m.token), http.StatusBadRequest)
}

// TestFinanceReceipts checks the receipt routes: upload, replace, download with the stored type,
// the rejections, and that deleting the transaction removes the file.
func TestFinanceReceipts(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]

	body := `{"kind":"expense","amountMinor":5,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `"}`
	transaction := decode[api.Transaction](t, send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token))
	path := m.workspace + "/transactions/" + transaction.Id.String() + "/receipt"

	files := func() int {
		entries, err := os.ReadDir(fs.receiptDir)
		if err != nil {
			t.Fatal(err)
		}

		return len(entries)
	}

	wantStatus(t, "download with none", send(t, fs.handler, http.MethodGet, path, "", m.token), http.StatusNotFound)
	wantStatus(t, "delete with none", send(t, fs.handler, http.MethodDelete, path, "", m.token), http.StatusNotFound)

	// A path-traversal name is only text.
	evil := url.QueryEscape("../../../etc/passwd")

	uploaded := decode[api.Transaction](t, wantStatus(t, "upload",
		sendFile(t, fs.handler, http.MethodPut, path+"?fileName="+evil, pdfFile, "application/pdf", m.token), http.StatusOK))
	if uploaded.Receipt == nil || uploaded.Receipt.FileName != "../../../etc/passwd" || uploaded.Receipt.ContentType != "application/pdf" ||
		uploaded.Receipt.SizeBytes != int64(len(pdfFile)) {
		t.Fatalf("receipt = %+v", uploaded.Receipt)
	}

	if files() != 1 {
		t.Fatalf("files = %d, want 1", files())
	}

	// The header says PNG but the bytes are a PDF: the sniffed type wins.
	lying := decode[api.Transaction](t, wantStatus(t, "lying header",
		sendFile(t, fs.handler, http.MethodPut, path+"?fileName=a.png", pdfFile, "image/png", m.token), http.StatusOK))
	if lying.Receipt == nil || lying.Receipt.ContentType != "application/pdf" {
		t.Errorf("receipt = %+v, want the sniffed PDF type", lying.Receipt)
	}

	// Replace with a real PNG.
	wantStatus(t, "replace", sendFile(t, fs.handler, http.MethodPut, path+"?fileName=photo.png", pngFile, "image/png", m.token), http.StatusOK)

	if files() != 1 {
		t.Errorf("files after replace = %d, want 1", files())
	}

	download := wantStatus(t, "download", send(t, fs.handler, http.MethodGet, path, "", m.token), http.StatusOK)
	if download.Header().Get("Content-Type") != "image/png" || !bytes.Equal(download.Body.Bytes(), pngFile) {
		t.Errorf("download = %q %q, want the PNG", download.Header().Get("Content-Type"), download.Body.Bytes())
	}

	wantMessage(t, "wrong type", sendFile(t, fs.handler, http.MethodPut, path+"?fileName=n.pdf", []byte("plain text, not a pdf"), "application/pdf", m.token),
		http.StatusBadRequest, "PDF, JPEG or PNG")
	wantStatus(t, "any header", sendFile(t, fs.handler, http.MethodPut, path+"?fileName=n.pdf", pdfFile, "text/plain", m.token), http.StatusOK)
	wantMessage(t, "too large", sendFile(t, fs.handler, http.MethodPut, path+"?fileName=big.pdf",
		append([]byte("%PDF-"), make([]byte, receipts.MaxSizeBytes)...), "application/pdf", m.token), http.StatusBadRequest, "10 MB")
	wantStatus(t, "missing name", sendFile(t, fs.handler, http.MethodPut, path, pdfFile, "application/pdf", m.token), http.StatusBadRequest)

	if files() != 1 {
		t.Errorf("files after rejections = %d, want still 1", files())
	}

	wantStatus(t, "delete receipt", send(t, fs.handler, http.MethodDelete, path, "", m.token), http.StatusNoContent)

	if files() != 0 {
		t.Errorf("files after delete = %d, want 0", files())
	}

	// Deleting the transaction removes its receipt file too.
	wantStatus(t, "upload again", sendFile(t, fs.handler, http.MethodPut, path+"?fileName=b.pdf", pdfFile, "application/pdf", m.token), http.StatusOK)
	wantStatus(t, "delete transaction", send(t, fs.handler, http.MethodDelete, m.workspace+"/transactions/"+transaction.Id.String(), "", m.token), http.StatusNoContent)

	if files() != 0 {
		t.Errorf("files after the transaction went = %d, want 0", files())
	}
}

// TestFinanceConflicts checks the 409 answers: an update with a stale updatedAt, and a confirm or
// skip of an occurrence that is no longer due.
func TestFinanceConflicts(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]

	body := `{"kind":"expense","amountMinor":100,"occurredOn":"2027-01-31","accountId":"` + cash.Id.String() + `","repeat":"monthly"}`
	created := decode[api.Transaction](t, wantStatus(t, "create", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token), http.StatusCreated))
	path := m.workspace + "/transactions/" + created.Id.String()

	update := func(amount int, updatedAt time.Time) *httptest.ResponseRecorder {
		return send(t, fs.handler, http.MethodPut, path,
			fmt.Sprintf(`{"kind":"expense","amountMinor":%d,"occurredOn":"2027-01-31","accountId":%q,"expectedUpdatedAt":%q}`,
				amount, cash.Id, updatedAt.Format(time.RFC3339Nano)), m.token)
	}

	updated := decode[api.Transaction](t, wantStatus(t, "update with the current time", update(200, created.UpdatedAt), http.StatusOK))

	wantStatus(t, "update with a stale time", update(300, created.UpdatedAt), http.StatusConflict)

	got := decode[api.Transaction](t, send(t, fs.handler, http.MethodGet, path, "", m.token))
	if got.AmountMinor != 200 || !got.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Errorf("transaction = %+v, want it as the first update left it", got)
	}

	rules := decode[[]api.RecurringRule](t, send(t, fs.handler, http.MethodGet, m.workspace+"/recurring", "", m.token))
	rule := m.workspace + "/recurring/" + rules[0].Id.String()
	due := `{"expectedDueOn":"` + rules[0].NextDueOn.Format("2006-01-02") + `"}`

	wantStatus(t, "confirm", send(t, fs.handler, http.MethodPost, rule+"/confirm", due, m.token), http.StatusCreated)
	wantStatus(t, "confirm again", send(t, fs.handler, http.MethodPost, rule+"/confirm", due, m.token), http.StatusConflict)
	wantStatus(t, "skip a confirmed occurrence", send(t, fs.handler, http.MethodPost, rule+"/skip", due, m.token), http.StatusConflict)
	wantStatus(t, "skip without a body", send(t, fs.handler, http.MethodPost, rule+"/skip", "", m.token), http.StatusOK)
}
