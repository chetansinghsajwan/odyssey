package server_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// createProject creates a project through the API.
func createProject(t *testing.T, fs financeServer, m member, body string) api.Project {
	t.Helper()

	return decode[api.Project](t, wantStatus(t, "create project "+body, send(t, fs.handler, http.MethodPost, m.workspace+"/projects", body, m.token), http.StatusCreated))
}

// TestProjectApi walks the project routes: create with defaults, list and filter, update with a
// stale and a current time, the rules that answer 400 and 409, and delete.
func TestProjectApi(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	stranger := signUpMember(t, fs.handler, uuid.NewString()+"@example.com")

	website := createProject(t, fs, m, `{"name":"Website"}`)
	if website.Status != api.ProjectStatus("active") || website.ColorIndex != 1 || website.Description != "" || website.OwnerId != nil || website.StartsOn != nil {
		t.Errorf("created = %+v, want the defaults", website)
	}

	createProject(t, fs, m, `{"name":"Old","status":"archived","colorIndex":4,"description":"done","startsOn":"2026-01-01","endsOn":"2026-02-01"}`)

	list := decode[[]api.Project](t, wantStatus(t, "list", send(t, fs.handler, http.MethodGet, m.workspace+"/projects", "", m.token), http.StatusOK))
	if len(list) != 2 || list[0].Name != "Website" || list[1].Name != "Old" || list[1].StartsOn == nil || list[1].StartsOn.Format("2006-01-02") != "2026-01-01" {
		t.Fatalf("list = %+v, want Website then Old", list)
	}

	archived := decode[[]api.Project](t, wantStatus(t, "list archived", send(t, fs.handler, http.MethodGet, m.workspace+"/projects?status=archived", "", m.token), http.StatusOK))
	if len(archived) != 1 || archived[0].Name != "Old" {
		t.Errorf("archived = %+v, want Old", archived)
	}

	wantStatus(t, "bad status filter", send(t, fs.handler, http.MethodGet, m.workspace+"/projects?status=done", "", m.token), http.StatusBadRequest)

	wantMessage(t, "duplicate", send(t, fs.handler, http.MethodPost, m.workspace+"/projects", `{"name":"WEBSITE"}`, m.token), http.StatusConflict, "already exists")
	wantMessage(t, "empty name", send(t, fs.handler, http.MethodPost, m.workspace+"/projects", `{"name":" "}`, m.token), http.StatusBadRequest, "name")
	wantMessage(t, "dates", send(t, fs.handler, http.MethodPost, m.workspace+"/projects", `{"name":"X","startsOn":"2026-02-01","endsOn":"2026-01-01"}`, m.token), http.StatusBadRequest, "end date")
	wantMessage(t, "owner", send(t, fs.handler, http.MethodPost, m.workspace+"/projects", `{"name":"X","ownerId":"`+uuid.NewString()+`"}`, m.token), http.StatusBadRequest, "owner")
	wantStatus(t, "bad color", send(t, fs.handler, http.MethodPost, m.workspace+"/projects", `{"name":"X","colorIndex":9}`, m.token), http.StatusBadRequest)

	path := m.workspace + "/projects/" + website.Id.String()

	updated := decode[api.Project](t, wantStatus(t, "update",
		send(t, fs.handler, http.MethodPut, path, `{"name":"Website 2","colorIndex":3,"expectedUpdatedAt":"`+website.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00")+`"}`, m.token), http.StatusOK))
	if updated.Name != "Website 2" || updated.ColorIndex != 3 || !updated.UpdatedAt.After(website.UpdatedAt) {
		t.Errorf("updated = %+v", updated)
	}

	wantMessage(t, "stale update",
		send(t, fs.handler, http.MethodPut, path, `{"name":"Website 3","expectedUpdatedAt":"`+website.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00")+`"}`, m.token),
		http.StatusConflict, "changed by someone else")
	wantStatus(t, "update unknown", send(t, fs.handler, http.MethodPut, m.workspace+"/projects/"+uuid.NewString(), `{"name":"Ghost"}`, m.token), http.StatusNotFound)

	// Another workspace sees none of it: its routes answer 404, and so does its own project ID
	// used in this workspace.
	theirs := createProject(t, fs, stranger, `{"name":"Website 2"}`)

	for _, route := range []struct{ method, path, body string }{
		{http.MethodGet, m.workspace + "/projects", ""},
		{http.MethodPost, m.workspace + "/projects", `{"name":"Hijack"}`},
		{http.MethodPut, path, `{"name":"Hijack"}`},
		{http.MethodDelete, path, ""},
	} {
		wantStatus(t, "stranger "+route.method+" "+route.path, send(t, fs.handler, route.method, route.path, route.body, stranger.token), http.StatusNotFound)
		wantStatus(t, "no token "+route.method+" "+route.path, send(t, fs.handler, route.method, route.path, route.body, ""), http.StatusUnauthorized)
	}

	wantStatus(t, "their project in my workspace, update", send(t, fs.handler, http.MethodPut, m.workspace+"/projects/"+theirs.Id.String(), `{"name":"Mine"}`, m.token), http.StatusNotFound)
	wantStatus(t, "their project in my workspace, delete", send(t, fs.handler, http.MethodDelete, m.workspace+"/projects/"+theirs.Id.String(), "", m.token), http.StatusNotFound)

	wantStatus(t, "delete", send(t, fs.handler, http.MethodDelete, path, "", m.token), http.StatusNoContent)
	wantStatus(t, "delete twice", send(t, fs.handler, http.MethodDelete, path, "", m.token), http.StatusNotFound)

	// The name is free again.
	createProject(t, fs, m, `{"name":"Website 2"}`)
}

// TestProjectLinksApi walks a project through tasks and transactions: linking on create and update,
// the bulk set and clear, the transaction list filter, the refusal of another workspace's project,
// and what deleting the project leaves behind.
func TestProjectLinksApi(t *testing.T) {
	fs := newFinanceServer(t)
	m := signUpMember(t, fs.handler, fs.email)
	stranger := signUpMember(t, fs.handler, uuid.NewString()+"@example.com")

	project := createProject(t, fs, m, `{"name":"Launch"}`)
	theirs := createProject(t, fs, stranger, `{"name":"Theirs"}`)
	cash := decode[[]api.Account](t, send(t, fs.handler, http.MethodGet, m.workspace+"/accounts", "", m.token))[0]

	status := m.statuses["To do"].String()

	task := decode[api.Task](t, wantStatus(t, "create task",
		send(t, fs.handler, http.MethodPost, m.workspace+"/tasks", `{"title":"Ship","statusId":"`+status+`","projectId":"`+project.Id.String()+`"}`, m.token), http.StatusCreated))
	if task.ProjectId == nil || *task.ProjectId != project.Id {
		t.Fatalf("task = %+v, want it in the project", task)
	}

	wantMessage(t, "foreign project on a task",
		send(t, fs.handler, http.MethodPost, m.workspace+"/tasks", `{"title":"X","statusId":"`+status+`","projectId":"`+theirs.Id.String()+`"}`, m.token),
		http.StatusBadRequest, "project")

	other := createTask(t, fs.handler, m, "other")

	bulkPath := m.workspace + "/tasks/bulk-update"

	set := decode[[]api.Task](t, wantStatus(t, "bulk set",
		send(t, fs.handler, http.MethodPost, bulkPath, `{"ids":`+idsJSON(other.Id)+`,"changes":{"projectId":"`+project.Id.String()+`"}}`, m.token), http.StatusOK))
	if len(set) != 1 || set[0].ProjectId == nil {
		t.Errorf("bulk set = %+v, want the task in the project", set)
	}

	wantStatus(t, "bulk set and clear",
		send(t, fs.handler, http.MethodPost, bulkPath, `{"ids":`+idsJSON(other.Id)+`,"changes":{"projectId":"`+project.Id.String()+`","clearProject":true}}`, m.token), http.StatusBadRequest)

	cleared := decode[[]api.Task](t, wantStatus(t, "bulk clear",
		send(t, fs.handler, http.MethodPost, bulkPath, `{"ids":`+idsJSON(other.Id)+`,"changes":{"clearProject":true}}`, m.token), http.StatusOK))
	if len(cleared) != 1 || cleared[0].ProjectId != nil {
		t.Errorf("bulk clear = %+v, want no project", cleared)
	}

	transactionBody := func(projectID string) string {
		return `{"kind":"expense","amountMinor":500,"occurredOn":"2026-12-10","accountId":"` + cash.Id.String() + `","projectId":"` + projectID + `"}`
	}

	inProject := decode[api.Transaction](t, wantStatus(t, "create transaction",
		send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", transactionBody(project.Id.String()), m.token), http.StatusCreated))
	if inProject.ProjectId == nil || *inProject.ProjectId != project.Id {
		t.Fatalf("transaction = %+v, want it in the project", inProject)
	}

	wantStatus(t, "create without a project", send(t, fs.handler, http.MethodPost, m.workspace+"/transactions",
		`{"kind":"expense","amountMinor":700,"occurredOn":"2026-12-11","accountId":"`+cash.Id.String()+`"}`, m.token), http.StatusCreated)

	wantStatus(t, "foreign project on a transaction",
		send(t, fs.handler, http.MethodPost, m.workspace+"/transactions", transactionBody(theirs.Id.String()), m.token), http.StatusBadRequest)

	filtered := decode[[]api.Transaction](t, wantStatus(t, "list by project",
		send(t, fs.handler, http.MethodGet, m.workspace+"/transactions?from=2026-12-01&to=2026-12-31&projectId="+project.Id.String(), "", m.token), http.StatusOK))
	if len(filtered) != 1 || filtered[0].Id != inProject.Id {
		t.Errorf("filtered = %+v, want only the transaction in the project", filtered)
	}

	bulkTransactions := m.workspace + "/transactions/bulk-update"

	cleared2 := decode[[]api.Transaction](t, wantStatus(t, "bulk clear transactions",
		send(t, fs.handler, http.MethodPost, bulkTransactions, `{"ids":["`+inProject.Id.String()+`"],"changes":{"clearProject":true}}`, m.token), http.StatusOK))
	if len(cleared2) != 1 || cleared2[0].ProjectId != nil {
		t.Errorf("bulk clear = %+v, want no project", cleared2)
	}

	set2 := decode[[]api.Transaction](t, wantStatus(t, "bulk set transactions",
		send(t, fs.handler, http.MethodPost, bulkTransactions, `{"ids":["`+inProject.Id.String()+`"],"changes":{"projectId":"`+project.Id.String()+`"}}`, m.token), http.StatusOK))
	if len(set2) != 1 || set2[0].ProjectId == nil {
		t.Errorf("bulk set = %+v, want the project", set2)
	}

	wantStatus(t, "bulk with a foreign project", send(t, fs.handler, http.MethodPost, bulkTransactions,
		`{"ids":["`+inProject.Id.String()+`"],"changes":{"projectId":"`+theirs.Id.String()+`"}}`, m.token), http.StatusBadRequest)

	// Deleting the project keeps the task and the transaction, without a project.
	wantStatus(t, "delete project", send(t, fs.handler, http.MethodDelete, m.workspace+"/projects/"+project.Id.String(), "", m.token), http.StatusNoContent)

	gotTask := decode[api.Task](t, wantStatus(t, "get task", send(t, fs.handler, http.MethodGet, m.workspace+"/tasks/"+task.Id.String(), "", m.token), http.StatusOK))
	if gotTask.ProjectId != nil {
		t.Errorf("task project = %v, want none after the project was deleted", gotTask.ProjectId)
	}

	gotTransaction := decode[api.Transaction](t, wantStatus(t, "get transaction", send(t, fs.handler, http.MethodGet, m.workspace+"/transactions/"+inProject.Id.String(), "", m.token), http.StatusOK))
	if gotTransaction.ProjectId != nil {
		t.Errorf("transaction project = %v, want none after the project was deleted", gotTransaction.ProjectId)
	}
}
