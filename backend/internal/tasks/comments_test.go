package tasks_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// addMember signs up a second user named Grace and makes them a member of the fixture's workspace.
func (f fixture) addMember(t *testing.T) uuid.UUID {
	t.Helper()

	pool := testdb.Open(t)
	ctx := context.Background()

	user, err := accounts.New(pool).SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Grace", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	_, err = pool.Exec(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id) VALUES ($1, $2)`,
		f.workspaceID, user.ID,
	)
	if err != nil {
		t.Fatalf("add the member: %v", err)
	}

	return user.ID
}

// TestCommentsFlow checks adding, listing oldest first, editing and deleting comments, with the
// author's name on each.
func TestCommentsFlow(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	task := f.mustCreate(t, f.input("Discuss"))

	first, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, "  First line\nsecond line  ")
	if err != nil {
		t.Fatalf("CreateComment: %v", err)
	}

	if first.Body != "First line\nsecond line" || first.AuthorName != "Ada" || first.AuthorID != f.userID || first.TaskID != task.ID {
		t.Fatalf("comment = %+v, want a trimmed body by Ada on the task", first)
	}

	second, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.addMember(t), "Reply")
	if err != nil {
		t.Fatalf("CreateComment by a second member: %v", err)
	}

	list, err := f.service.ListComments(ctx, f.workspaceID, task.ID)
	if err != nil || len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("ListComments = %+v, %v, want the two comments oldest first", list, err)
	}

	if list[1].AuthorName != "Grace" {
		t.Errorf("author name = %q, want Grace", list[1].AuthorName)
	}

	edited, err := f.service.UpdateComment(ctx, f.workspaceID, task.ID, first.ID, f.userID, "Edited")
	if err != nil || edited.Body != "Edited" || edited.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatalf("UpdateComment = %+v, %v", edited, err)
	}

	err = f.service.DeleteComment(ctx, f.workspaceID, task.ID, first.ID, f.userID)
	if err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}

	list, err = f.service.ListComments(ctx, f.workspaceID, task.ID)
	if err != nil || len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("ListComments after delete = %+v, %v, want one comment", list, err)
	}

	wantKind(t, "delete again", f.service.DeleteComment(ctx, f.workspaceID, task.ID, first.ID, f.userID), tasks.KindNotFound)
}

// TestCommentBodyRules checks the empty and too-long bodies are refused.
func TestCommentBodyRules(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	task := f.mustCreate(t, f.input("Discuss"))

	for _, body := range []string{"", "   \n\t "} {
		_, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, body)
		wantKind(t, "empty body", err, tasks.KindInvalid)
	}

	_, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, strings.Repeat("x", tasks.MaxCommentLength+1))
	wantKind(t, "too long", err, tasks.KindInvalid)

	_, err = f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, strings.Repeat("é", tasks.MaxCommentLength))
	if err != nil {
		t.Errorf("a body of exactly %d characters: %v, want it accepted", tasks.MaxCommentLength, err)
	}

	comment, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, "ok")
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.service.UpdateComment(ctx, f.workspaceID, task.ID, comment.ID, f.userID, " ")
	wantKind(t, "empty edit", err, tasks.KindInvalid)
}

// TestOnlyTheAuthorChangesAComment checks that another member gets a forbidden error.
func TestOnlyTheAuthorChangesAComment(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	task := f.mustCreate(t, f.input("Discuss"))
	other := f.addMember(t)

	comment, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, "Mine")
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.service.UpdateComment(ctx, f.workspaceID, task.ID, comment.ID, other, "Hijack")
	wantKind(t, "edit by another member", err, tasks.KindForbidden)
	wantKind(t, "delete by another member", f.service.DeleteComment(ctx, f.workspaceID, task.ID, comment.ID, other), tasks.KindForbidden)

	list, err := f.service.ListComments(ctx, f.workspaceID, task.ID)
	if err != nil || len(list) != 1 || list[0].Body != "Mine" {
		t.Fatalf("ListComments = %+v, %v, want the comment unchanged", list, err)
	}
}

// TestCommentsStayInTheirTask checks unknown tasks and comments of other tasks or workspaces.
func TestCommentsStayInTheirTask(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()
	task := f.mustCreate(t, f.input("A"))
	another := f.mustCreate(t, f.input("B"))

	comment, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, "On A")
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.service.ListComments(ctx, f.workspaceID, uuid.New())
	wantKind(t, "unknown task", err, tasks.KindNotFound)

	_, err = other.service.ListComments(ctx, other.workspaceID, task.ID)
	wantKind(t, "task of another workspace", err, tasks.KindNotFound)

	_, err = f.service.UpdateComment(ctx, f.workspaceID, another.ID, comment.ID, f.userID, "x")
	wantKind(t, "comment on another task", err, tasks.KindNotFound)
}

// TestDeletingATaskDeletesItsComments checks that the comments go with their task.
func TestDeletingATaskDeletesItsComments(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	task := f.mustCreate(t, f.input("Doomed"))

	_, err := f.service.CreateComment(ctx, f.workspaceID, task.ID, f.userID, "Bye")
	if err != nil {
		t.Fatal(err)
	}

	err = f.service.DeleteTask(ctx, f.workspaceID, task.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.service.ListComments(ctx, f.workspaceID, task.ID)
	wantKind(t, "comments of a deleted task", err, tasks.KindNotFound)

	var live int

	err = testdb.Open(t).QueryRow(ctx,
		`SELECT count(*) FROM task_comments WHERE task_id = $1 AND deleted_at IS NULL`, task.ID,
	).Scan(&live)
	if err != nil || live != 0 {
		t.Errorf("live comments = %d, %v, want 0", live, err)
	}
}
