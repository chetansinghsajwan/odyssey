package server_test

import (
	"net/http"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// createExpense creates an expense on the account through the API.
func createExpense(t *testing.T, fs financeServer, m member, accountID uuid.UUID, payee string) api.Transaction {
	t.Helper()

	body := `{"kind":"expense","amountMinor":500,"occurredOn":"2026-12-10","accountId":"` + accountID.String() + `","payee":"` + payee + `"}`

	return decode[api.Transaction](t, wantStatus(t, "create "+payee,
		send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", body, m.token), http.StatusCreated))
}

// TestBulkTransactionApi walks the bulk transaction routes: a change that keeps the order of the
// IDs, the refused requests that change nothing, and a delete that removes the receipt files.
func TestBulkTransactionApi(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)

	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]
	bank := decode[api.Account](t, send(t, fs.handler, http.MethodPost, m.workspace+"/accounts", `{"name":"Bank","kind":"bank"}`, m.token))
	groceries := decode[[]api.Category](t, send(t, fs.handler, http.MethodGet, m.workspace+"/categories", "", m.token))[2]

	a, b := createExpense(t, fs, m, cash.Id, "A"), createExpense(t, fs, m, cash.Id, "B")

	transfer := `{"kind":"transfer","amountMinor":100,"occurredOn":"2026-12-11","accountId":"` + cash.Id.String() + `","toAccountId":"` + bank.Id.String() + `","payee":"Move"}`
	moved := decode[api.Transaction](t, wantStatus(t, "transfer", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", transfer, m.token), http.StatusCreated))

	path := m.workspace + "/transactions/bulk-update"
	body := `{"ids":` + idsJSON(b.Id, a.Id) + `,"changes":{"categoryId":"` + groceries.Id.String() + `","accountId":"` + bank.Id.String() + `"}}`

	updated := decode[[]api.Transaction](t, wantStatus(t, "bulk update", send(t, fs.handler, http.MethodPost, path, body, m.token), http.StatusOK))
	if len(updated) != 2 || updated[0].Id != b.Id || updated[1].Id != a.Id {
		t.Fatalf("updated = %+v, want B then A", updated)
	}

	for _, transaction := range updated {
		if transaction.CategoryId == nil || *transaction.CategoryId != groceries.Id || transaction.AccountId != bank.Id || transaction.AmountMinor != 500 {
			t.Errorf("transaction %s = %+v, want the new category and account and the same amount", transaction.Payee, transaction)
		}
	}

	cases := []struct {
		name    string
		body    string
		want    int
		message string
	}{
		{"unknown ID", `{"ids":` + idsJSON(a.Id, uuid.New()) + `,"changes":{"clearCategory":true}}`, http.StatusNotFound, "does not exist"},
		{"no IDs", `{"ids":[],"changes":{"clearCategory":true}}`, http.StatusBadRequest, "at least one"},
		{"duplicate ID", `{"ids":` + idsJSON(a.Id, a.Id) + `,"changes":{"clearCategory":true}}`, http.StatusBadRequest, "more than once"},
		{"no changes", `{"ids":` + idsJSON(a.Id) + `,"changes":{}}`, http.StatusBadRequest, "at least one field"},
		{"category and clear", `{"ids":` + idsJSON(a.Id) + `,"changes":{"categoryId":"` + groceries.Id.String() + `","clearCategory":true}}`, http.StatusBadRequest, "not both"},
		{"category for a transfer", `{"ids":` + idsJSON(a.Id, moved.Id) + `,"changes":{"categoryId":"` + groceries.Id.String() + `"}}`, http.StatusBadRequest, "Move"},
		{"unknown account", `{"ids":` + idsJSON(a.Id) + `,"changes":{"accountId":"` + uuid.NewString() + `"}}`, http.StatusBadRequest, "account"},
		{"not a UUID", `{"ids":["abc"],"changes":{"clearCategory":true}}`, http.StatusBadRequest, ""},
		{"no body", ``, http.StatusBadRequest, ""},
	}

	for _, c := range cases {
		wantMessage(t, c.name, send(t, fs.handler, http.MethodPost, path, c.body, m.token), c.want, c.message)
	}

	got := decode[api.Transaction](t, send(t, fs.handler, http.MethodGet, m.workspace+"/transactions/"+a.Id.String(), "", m.token))
	if got.CategoryId == nil || got.AccountId != bank.Id {
		t.Errorf("transaction after the refused requests = %+v, want the earlier change kept", got)
	}

	upload := m.workspace + "/transactions/" + a.Id.String() + "/receipt?fileName=bill.pdf"
	wantStatus(t, "receipt", sendFile(t, fs.handler, http.MethodPut, upload, pdfFile, "application/pdf", m.token), http.StatusOK)

	deletePath := m.workspace + "/transactions/bulk-delete"

	wantStatus(t, "delete with an unknown ID", send(t, fs.handler, http.MethodPost, deletePath, `{"ids":`+idsJSON(a.Id, uuid.New())+`}`, m.token), http.StatusNotFound)
	wantStatus(t, "delete with no IDs", send(t, fs.handler, http.MethodPost, deletePath, `{"ids":[]}`, m.token), http.StatusBadRequest)

	if files, err := os.ReadDir(fs.receiptDir); err != nil || len(files) != 1 {
		t.Fatalf("receipt files after the refused deletes = %d, %v, want 1", len(files), err)
	}

	wantStatus(t, "delete", send(t, fs.handler, http.MethodPost, deletePath, `{"ids":`+idsJSON(a.Id, b.Id)+`}`, m.token), http.StatusNoContent)

	list := decode[[]api.Transaction](t, send(t, fs.handler, http.MethodGet, m.workspace+"/transactions?from=2000-01-01&to=2100-01-01", "", m.token))
	if len(list) != 1 || list[0].Id != moved.Id {
		t.Fatalf("transactions after the delete = %+v, want only the transfer", list)
	}

	if files, err := os.ReadDir(fs.receiptDir); err != nil || len(files) != 0 {
		t.Errorf("receipt files after the delete = %d, %v, want none", len(files), err)
	}
}

// TestBulkTransactionApiRejectsOtherUsers checks that a stranger gets 404, a request with no
// session gets 401, and the owner's transactions are left alone.
func TestBulkTransactionApiRejectsOtherUsers(t *testing.T) {
	fs := newFinanceServer(t)
	owner := signUpMember(t, fs.handler, fs.email)
	stranger := signUpMember(t, fs.handler, uuid.NewString()+"@example.com")

	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, owner.workspace+"/accounts", "", owner.token))[0]
	transaction := createExpense(t, fs, owner, cash.Id, "Private")

	updateBody := `{"ids":` + idsJSON(transaction.Id) + `,"changes":{"clearCategory":true}}`
	deleteBody := `{"ids":` + idsJSON(transaction.Id) + `}`

	for _, route := range []struct{ path, body string }{
		{"/transactions/bulk-update", updateBody},
		{"/transactions/bulk-delete", deleteBody},
	} {
		wantStatus(t, "stranger "+route.path, send(t, fs.handler, http.MethodPost, owner.workspace+route.path, route.body, stranger.token), http.StatusNotFound)
		wantStatus(t, "no session "+route.path, send(t, fs.handler, http.MethodPost, owner.workspace+route.path, route.body, ""), http.StatusUnauthorized)

		// The stranger's own workspace does not find the owner's transaction by ID.
		wantStatus(t, "own workspace "+route.path, send(t, fs.handler, http.MethodPost, stranger.workspace+route.path, route.body, stranger.token), http.StatusNotFound)
	}

	wantStatus(t, "owner still has it", send(t, fs.handler, http.MethodGet, owner.workspace+"/transactions/"+transaction.Id.String(), "", owner.token), http.StatusOK)
}
