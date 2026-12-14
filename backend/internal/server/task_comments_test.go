package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// joinWorkspace signs up a user and makes them a member of the owner's workspace.
func joinWorkspace(t *testing.T, handler http.Handler, owner member) member {
	t.Helper()

	joiner := signUpMember(t, handler, uuid.NewString()+"@example.com")

	response := send(t, handler, http.MethodGet, "/me", "", joiner.token)
	if response.Code != http.StatusOK {
		t.Fatalf("me = %d, want 200", response.Code)
	}

	user := decode[api.User](t, response)

	_, err := testdb.Open(t).Exec(t.Context(),
		`INSERT INTO workspace_members (workspace_id, user_id) VALUES ($1, $2)`,
		strings.TrimPrefix(owner.workspace, "/workspaces/"), user.Id,
	)
	if err != nil {
		t.Fatalf("add the member: %v", err)
	}

	joiner.workspace = owner.workspace

	return joiner
}

// createTaskFor creates a task in the member's workspace and returns its comments path.
func createTaskFor(t *testing.T, handler http.Handler, m member) string {
	t.Helper()

	body := `{"title":"Talk","statusId":"` + m.statuses["To do"].String() + `"}`

	response := send(t, handler, http.MethodPost, m.workspace+"/tasks", body, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create task = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	return m.workspace + "/tasks/" + decode[api.Task](t, response).Id.String() + "/comments"
}

// TestTaskCommentsApiFlow walks add, list, edit and delete as the author.
func TestTaskCommentsApiFlow(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)
	path := createTaskFor(t, handler, m)

	response := send(t, handler, http.MethodGet, path, "", m.token)
	if list := decode[[]api.Comment](t, response); response.Code != http.StatusOK || len(list) != 0 {
		t.Fatalf("list = %d %v, want 200 and no comments", response.Code, list)
	}

	response = send(t, handler, http.MethodPost, path, `{"body":" Hello \nthere "}`, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	comment := decode[api.Comment](t, response)
	if comment.Body != "Hello \nthere" || comment.AuthorName != "Ada" {
		t.Fatalf("comment = %+v, want a trimmed body by Ada", comment)
	}

	one := path + "/" + comment.Id.String()

	response = send(t, handler, http.MethodPut, one, `{"body":"Changed"}`, m.token)
	if response.Code != http.StatusOK || decode[api.Comment](t, response).Body != "Changed" {
		t.Fatalf("update = %d, want 200 with the new body", response.Code)
	}

	response = send(t, handler, http.MethodGet, path, "", m.token)
	if list := decode[[]api.Comment](t, response); len(list) != 1 || list[0].Body != "Changed" {
		t.Fatalf("list = %v, want the changed comment", list)
	}

	response = send(t, handler, http.MethodDelete, one, "", m.token)
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", response.Code)
	}

	response = send(t, handler, http.MethodDelete, one, "", m.token)
	if response.Code != http.StatusNotFound {
		t.Fatalf("delete again = %d, want 404", response.Code)
	}
}

// TestTaskCommentsApiAccess checks that a session is required and another workspace's user cannot
// read or write comments.
func TestTaskCommentsApiAccess(t *testing.T) {
	handler, email := newAuthServer(t)
	owner := signUpMember(t, handler, email)
	stranger := signUpMember(t, handler, uuid.NewString()+"@example.com")
	path := createTaskFor(t, handler, owner)

	response := send(t, handler, http.MethodPost, path, `{"body":"secret"}`, owner.token)
	comment := decode[api.Comment](t, response)

	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, path, ""},
		{http.MethodPost, path, `{"body":"hi"}`},
		{http.MethodPut, path + "/" + comment.Id.String(), `{"body":"hi"}`},
		{http.MethodDelete, path + "/" + comment.Id.String(), ""},
	} {
		response = send(t, handler, c.method, c.path, c.body, "")
		if response.Code != http.StatusUnauthorized {
			t.Errorf("no session %s = %d, want 401", c.method, response.Code)
		}

		response = send(t, handler, c.method, c.path, c.body, stranger.token)
		if response.Code != http.StatusNotFound {
			t.Errorf("stranger %s = %d, want 404", c.method, response.Code)
		}
	}
}

// TestTaskCommentsApiOnlyTheAuthorChanges checks that another member can read and add comments
// but gets 403 when changing someone else's.
func TestTaskCommentsApiOnlyTheAuthorChanges(t *testing.T) {
	handler, email := newAuthServer(t)
	owner := signUpMember(t, handler, email)
	peer := joinWorkspace(t, handler, owner)
	path := createTaskFor(t, handler, owner)

	response := send(t, handler, http.MethodPost, path, `{"body":"Mine"}`, owner.token)
	comment := decode[api.Comment](t, response)
	one := path + "/" + comment.Id.String()

	response = send(t, handler, http.MethodGet, path, "", peer.token)
	if list := decode[[]api.Comment](t, response); response.Code != http.StatusOK || len(list) != 1 {
		t.Fatalf("peer list = %d %v, want 200 and one comment", response.Code, list)
	}

	response = send(t, handler, http.MethodPost, path, `{"body":"Reply"}`, peer.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("peer create = %d, want 201", response.Code)
	}

	for _, c := range []struct{ method, body string }{{http.MethodPut, `{"body":"Hijack"}`}, {http.MethodDelete, ""}} {
		response = send(t, handler, c.method, one, c.body, peer.token)
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"message"`) {
			t.Errorf("peer %s = %d (body %q), want 403 with a message", c.method, response.Code, response.Body.String())
		}
	}

	response = send(t, handler, http.MethodGet, path, "", owner.token)
	if list := decode[[]api.Comment](t, response); len(list) != 2 || list[0].Body != "Mine" || list[1].AuthorName != "Ada" {
		t.Fatalf("list = %+v, want Mine then the reply, both by users named Ada", list)
	}
}

// TestTaskCommentsApiErrors checks the validation and not-found statuses.
func TestTaskCommentsApiErrors(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)
	path := createTaskFor(t, handler, m)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"empty body", http.MethodPost, path, `{"body":""}`, http.StatusBadRequest},
		{"blank body", http.MethodPost, path, `{"body":"  \n "}`, http.StatusBadRequest},
		{"too long", http.MethodPost, path, `{"body":"` + strings.Repeat("x", 4001) + `"}`, http.StatusBadRequest},
		{"no body field", http.MethodPost, path, `{}`, http.StatusBadRequest},
		{"unknown task", http.MethodGet, m.workspace + "/tasks/" + uuid.NewString() + "/comments", "", http.StatusNotFound},
		{"unknown comment", http.MethodPut, path + "/" + uuid.NewString(), `{"body":"x"}`, http.StatusNotFound},
	}

	for _, c := range cases {
		response := send(t, handler, c.method, c.path, c.body, m.token)
		if response.Code != c.want {
			t.Errorf("%s: status = %d, want %d (body %q)", c.name, response.Code, c.want, response.Body.String())
		}
	}
}

// TestTaskCommentsGoWithTheTask checks that a deleted task's comments are gone.
func TestTaskCommentsGoWithTheTask(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)
	path := createTaskFor(t, handler, m)

	send(t, handler, http.MethodPost, path, `{"body":"Bye"}`, m.token)

	response := send(t, handler, http.MethodDelete, strings.TrimSuffix(path, "/comments"), "", m.token)
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete task = %d, want 204", response.Code)
	}

	response = send(t, handler, http.MethodGet, path, "", m.token)
	if response.Code != http.StatusNotFound {
		t.Errorf("list comments of a deleted task = %d, want 404", response.Code)
	}
}
