package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// idsJSON returns the IDs as the text of a JSON array.
func idsJSON(ids ...uuid.UUID) string {
	texts := make([]string, len(ids))
	for i, id := range ids {
		texts[i] = `"` + id.String() + `"`
	}

	return "[" + strings.Join(texts, ",") + "]"
}

// createTask creates a task in the To do status through the API.
func createTask(t *testing.T, handler http.Handler, m member, title string) api.Task {
	t.Helper()

	body := `{"title":"` + title + `","statusId":"` + m.statuses["To do"].String() + `"}`

	return decode[api.Task](t, wantStatus(t, "create "+title, send(t, handler, http.MethodPost, m.workspace+"/tasks", body, m.token), http.StatusCreated))
}

// TestBulkTaskApi walks the bulk task routes: a change that keeps the order of the IDs, a refused
// request that changes nothing, and a delete.
func TestBulkTaskApi(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)

	a, b := createTask(t, handler, m, "a"), createTask(t, handler, m, "b")
	path := m.workspace + "/tasks/bulk-update"

	body := `{"ids":` + idsJSON(b.Id, a.Id) + `,"changes":{"statusId":"` + m.statuses["Done"].String() + `","priority":"high"}}`

	updated := decode[[]api.Task](t, wantStatus(t, "bulk update", send(t, handler, http.MethodPost, path, body, m.token), http.StatusOK))
	if len(updated) != 2 || updated[0].Id != b.Id || updated[1].Id != a.Id {
		t.Fatalf("updated = %+v, want b then a", updated)
	}

	for _, task := range updated {
		if task.StatusId != m.statuses["Done"] || task.Priority != api.High {
			t.Errorf("task %s = %+v, want Done and high", task.Title, task)
		}
	}

	cases := []struct {
		name    string
		body    string
		want    int
		message string
	}{
		{"unknown ID", `{"ids":` + idsJSON(a.Id, uuid.New()) + `,"changes":{"priority":"low"}}`, http.StatusNotFound, "does not exist"},
		{"no IDs", `{"ids":[],"changes":{"priority":"low"}}`, http.StatusBadRequest, "at least one"},
		{"duplicate ID", `{"ids":` + idsJSON(a.Id, a.Id) + `,"changes":{"priority":"low"}}`, http.StatusBadRequest, "more than once"},
		{"no changes", `{"ids":` + idsJSON(a.Id) + `,"changes":{}}`, http.StatusBadRequest, "at least one field"},
		{"assignee and clear", `{"ids":` + idsJSON(a.Id) + `,"changes":{"assigneeId":"` + uuid.NewString() + `","clearAssignee":true}}`, http.StatusBadRequest, "not both"},
		{"bad priority", `{"ids":` + idsJSON(a.Id) + `,"changes":{"priority":"huge"}}`, http.StatusBadRequest, "priority"},
		{"not a UUID", `{"ids":["abc"],"changes":{"priority":"low"}}`, http.StatusBadRequest, ""},
		{"no body", ``, http.StatusBadRequest, ""},
	}

	for _, c := range cases {
		response := send(t, handler, http.MethodPost, path, c.body, m.token)
		wantMessage(t, c.name, response, c.want, c.message)
	}

	list := decode[[]api.Task](t, send(t, handler, http.MethodGet, m.workspace+"/tasks", "", m.token))
	for _, task := range list {
		if task.Priority != api.High {
			t.Errorf("task %s priority = %s, want high after the refused requests", task.Title, task.Priority)
		}
	}

	deletePath := m.workspace + "/tasks/bulk-delete"

	wantStatus(t, "delete with an unknown ID", send(t, handler, http.MethodPost, deletePath, `{"ids":`+idsJSON(a.Id, uuid.New())+`}`, m.token), http.StatusNotFound)
	wantStatus(t, "delete with no IDs", send(t, handler, http.MethodPost, deletePath, `{"ids":[]}`, m.token), http.StatusBadRequest)
	wantStatus(t, "delete", send(t, handler, http.MethodPost, deletePath, `{"ids":`+idsJSON(a.Id, b.Id)+`}`, m.token), http.StatusNoContent)

	if list = decode[[]api.Task](t, send(t, handler, http.MethodGet, m.workspace+"/tasks", "", m.token)); len(list) != 0 {
		t.Fatalf("tasks after the delete = %d, want 0", len(list))
	}
}

// TestBulkTaskApiRejectsOtherUsers checks that a stranger gets 404, a request with no session gets
// 401, and the owner's tasks are left alone.
func TestBulkTaskApiRejectsOtherUsers(t *testing.T) {
	handler, email := newAuthServer(t)
	owner := signUpMember(t, handler, email)
	stranger := signUpMember(t, handler, uuid.NewString()+"@example.com")

	task := createTask(t, handler, owner, "private")
	updateBody := `{"ids":` + idsJSON(task.Id) + `,"changes":{"priority":"urgent"}}`
	deleteBody := `{"ids":` + idsJSON(task.Id) + `}`

	for _, route := range []struct{ path, body string }{
		{"/tasks/bulk-update", updateBody},
		{"/tasks/bulk-delete", deleteBody},
	} {
		wantStatus(t, "stranger "+route.path, send(t, handler, http.MethodPost, owner.workspace+route.path, route.body, stranger.token), http.StatusNotFound)
		wantStatus(t, "no session "+route.path, send(t, handler, http.MethodPost, owner.workspace+route.path, route.body, ""), http.StatusUnauthorized)

		// The stranger's own workspace does not find the owner's task by ID.
		wantStatus(t, "own workspace "+route.path, send(t, handler, http.MethodPost, stranger.workspace+route.path, route.body, stranger.token), http.StatusNotFound)
	}

	got := decode[api.Task](t, send(t, handler, http.MethodGet, owner.workspace+"/tasks/"+task.Id.String(), "", owner.token))
	if got.Priority != api.None {
		t.Errorf("owner's task priority = %s, want it unchanged", got.Priority)
	}
}
