package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// member is a signed-up user with the token and personal workspace the API gave them.
type member struct {
	// token is the session token.
	token string

	// workspace is the personal workspace's path prefix, such as /workspaces/<id>.
	workspace string

	// statuses are the preset statuses by name.
	statuses map[string]uuid.UUID
}

// decode reads a JSON response body into a value.
func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()

	var value T

	err := json.NewDecoder(response.Body).Decode(&value)
	if err != nil {
		t.Fatalf("decode %T: %v (body %q)", value, err, response.Body.String())
	}

	return value
}

// signUpMember signs up a user in Asia/Kolkata and returns their token, workspace and statuses.
func signUpMember(t *testing.T, handler http.Handler, email string) member {
	t.Helper()

	response := send(t, handler, http.MethodPost, "/auth/sign-up",
		`{"email":"`+email+`","password":"a long enough password","displayName":"Ada","timeZone":"Asia/Kolkata"}`, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("sign-up status = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	m := member{token: decodeSession(t, response).Token, statuses: map[string]uuid.UUID{}}

	response = send(t, handler, http.MethodGet, "/workspaces", "", m.token)
	workspaces := decode[[]api.Workspace](t, response)

	if len(workspaces) != 1 || !workspaces[0].IsPersonal || workspaces[0].TimeZone != "Asia/Kolkata" {
		t.Fatalf("workspaces = %+v, want one personal workspace in Asia/Kolkata", workspaces)
	}

	m.workspace = "/workspaces/" + workspaces[0].Id.String()

	response = send(t, handler, http.MethodGet, m.workspace+"/statuses", "", m.token)
	for _, status := range decode[[]api.Status](t, response) {
		m.statuses[status.Name] = status.Id
	}

	return m
}

// TestTaskApiFlow walks the task API: create a task with a duration, move it to another status,
// add a subtask and a dependency, then delete.
func TestTaskApiFlow(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)

	if len(m.statuses) != 5 {
		t.Fatalf("statuses = %v, want the five presets", m.statuses)
	}

	// Monday 14 December 2026, 09:00 in India: 16 working hours end on Tuesday at 17:00.
	body := `{"title":"Write the plan","statusId":"` + m.statuses["To do"].String() + `","priority":"high",` +
		`"startsAt":"2026-12-14T09:00:00+05:30","durationHours":16}`

	response := send(t, handler, http.MethodPost, m.workspace+"/tasks", body, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create task = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	task := decode[api.Task](t, response)

	if task.EndsAt == nil || task.EndsAt.UTC().Format("2006-01-02T15:04") != "2026-12-15T11:30" {
		t.Fatalf("end = %v, want 2026-12-15T11:30 UTC (Tuesday 17:00 in India)", task.EndsAt)
	}

	// Move the task to In progress with a full replacement.
	move := `{"title":"Write the plan","statusId":"` + m.statuses["In progress"].String() + `","priority":"high",` +
		`"startsAt":"2026-12-14T09:00:00+05:30","durationHours":16}`

	response = send(t, handler, http.MethodPut, m.workspace+"/tasks/"+task.Id.String(), move, m.token)
	if response.Code != http.StatusOK || decode[api.Task](t, response).StatusId != m.statuses["In progress"] {
		t.Fatalf("move task = %d, want 200 in progress", response.Code)
	}

	subtask := `{"title":"Draft","statusId":"` + m.statuses["To do"].String() + `","parentId":"` + task.Id.String() + `"}`

	response = send(t, handler, http.MethodPost, m.workspace+"/tasks", subtask, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create subtask = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	child := decode[api.Task](t, response)

	dependency := `{"predecessorId":"` + child.Id.String() + `","successorId":"` + task.Id.String() + `","type":"finish_to_start","lagHours":2}`

	response = send(t, handler, http.MethodPost, m.workspace+"/dependencies", dependency, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create dependency = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	response = send(t, handler, http.MethodGet, m.workspace+"/tasks", "", m.token)
	if tasks := decode[[]api.Task](t, response); len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}

	response = send(t, handler, http.MethodDelete, m.workspace+"/tasks/"+task.Id.String(), "", m.token)
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete task = %d, want 204", response.Code)
	}

	response = send(t, handler, http.MethodGet, m.workspace+"/tasks", "", m.token)
	if tasks := decode[[]api.Task](t, response); len(tasks) != 0 {
		t.Fatalf("tasks after delete = %d, want 0 (subtasks go with their parent)", len(tasks))
	}
}

// TestTaskApiRejectsOtherUsers checks that a user cannot reach another user's workspace, and that
// a request with no session is refused.
func TestTaskApiRejectsOtherUsers(t *testing.T) {
	handler, email := newAuthServer(t)
	owner := signUpMember(t, handler, email)
	stranger := signUpMember(t, handler, uuid.NewString()+"@example.com")

	for _, path := range []string{"/tasks", "/statuses", "/tags", "/dependencies"} {
		response := send(t, handler, http.MethodGet, owner.workspace+path, "", stranger.token)
		if response.Code != http.StatusNotFound {
			t.Errorf("stranger GET %s = %d, want 404", path, response.Code)
		}

		response = send(t, handler, http.MethodGet, owner.workspace+path, "", "")
		if response.Code != http.StatusUnauthorized {
			t.Errorf("no session GET %s = %d, want 401", path, response.Code)
		}
	}

	body := `{"title":"sneaky","statusId":"` + owner.statuses["To do"].String() + `"}`

	response := send(t, handler, http.MethodPost, owner.workspace+"/tasks", body, stranger.token)
	if response.Code != http.StatusNotFound {
		t.Errorf("stranger POST /tasks = %d, want 404", response.Code)
	}
}

// TestTaskApiErrors checks that service errors become the right status codes and messages.
func TestTaskApiErrors(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)

	status := m.statuses["To do"].String()

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"empty title", http.MethodPost, "/tasks", `{"title":"","statusId":"` + status + `"}`, http.StatusBadRequest},
		{"bad priority", http.MethodPost, "/tasks", `{"title":"x","statusId":"` + status + `","priority":"huge"}`, http.StatusBadRequest},
		{"unknown status", http.MethodPost, "/tasks", `{"title":"x","statusId":"` + uuid.NewString() + `"}`, http.StatusBadRequest},
		{"not a uuid", http.MethodPost, "/tasks", `{"title":"x","statusId":"abc"}`, http.StatusBadRequest},
		{"unknown task", http.MethodGet, "/tasks/" + uuid.NewString(), "", http.StatusNotFound},
		{"duplicate tag", http.MethodPost, "/tags", `{"name":"a"}`, http.StatusCreated},
		{"duplicate tag again", http.MethodPost, "/tags", `{"name":"A"}`, http.StatusConflict},
		{"bad status category", http.MethodPost, "/statuses", `{"name":"x","category":"nope","position":1}`, http.StatusBadRequest},
		{"delete an unused status", http.MethodDelete, "/statuses/" + status, "", http.StatusNoContent},
	}

	for _, c := range cases {
		response := send(t, handler, c.method, m.workspace+c.path, c.body, m.token)
		if response.Code != c.want {
			t.Errorf("%s: status = %d, want %d (body %q)", c.name, response.Code, c.want, response.Body.String())
		}

		if response.Code >= 400 && !strings.Contains(response.Body.String(), `"message"`) {
			t.Errorf("%s: body = %q, want an error message", c.name, response.Body.String())
		}
	}
}

// TestTaskApiStaleUpdateAndLimits checks that an update with an old updatedAt answers 409 and
// changes nothing, and that a title or duration beyond the limits answers 400.
func TestTaskApiStaleUpdateAndLimits(t *testing.T) {
	handler, email := newAuthServer(t)
	m := signUpMember(t, handler, email)

	status := m.statuses["To do"].String()

	response := send(t, handler, http.MethodPost, m.workspace+"/tasks", `{"title":"first","statusId":"`+status+`"}`, m.token)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d (body %q)", response.Code, response.Body.String())
	}

	created := decode[api.Task](t, response)
	path := m.workspace + "/tasks/" + created.Id.String()
	stamp := created.UpdatedAt.Format(time.RFC3339Nano)

	response = send(t, handler, http.MethodPut, path, `{"title":"second","statusId":"`+status+`","expectedUpdatedAt":"`+stamp+`"}`, m.token)
	if response.Code != http.StatusOK {
		t.Fatalf("update with the current updatedAt: status = %d (body %q)", response.Code, response.Body.String())
	}

	response = send(t, handler, http.MethodPut, path, `{"title":"stale","statusId":"`+status+`","expectedUpdatedAt":"`+stamp+`"}`, m.token)
	if response.Code != http.StatusConflict {
		t.Errorf("stale update: status = %d, want 409 (body %q)", response.Code, response.Body.String())
	}

	response = send(t, handler, http.MethodGet, path, "", m.token)
	if got := decode[api.Task](t, response); got.Title != "second" {
		t.Errorf("title after the stale update = %q, want second", got.Title)
	}

	longTitle := strings.Repeat("a", 301)

	for name, body := range map[string]string{
		"long title":    `{"title":"` + longTitle + `","statusId":"` + status + `"}`,
		"huge duration": `{"title":"x","statusId":"` + status + `","durationHours":1e30}`,
	} {
		response = send(t, handler, http.MethodPost, m.workspace+"/tasks", body, m.token)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400 (body %q)", name, response.Code, response.Body.String())
		}
	}
}
