package dbx_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"
)

func TestUniqueIDsKeepsTheFirstSeenOrder(t *testing.T) {
	a, b := uuid.New(), uuid.New()

	got := dbx.UniqueIDs([]uuid.UUID{b, a, b, a})
	if len(got) != 2 || got[0] != b || got[1] != a {
		t.Fatalf("UniqueIDs = %v, want [%v %v]", got, b, a)
	}
}

func TestErrorChecksSeeThroughWrapping(t *testing.T) {
	unique := fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"})
	if !dbx.IsUniqueViolation(unique) || dbx.IsUniqueViolation(errors.New("other")) {
		t.Fatal("IsUniqueViolation is wrong")
	}

	if !dbx.IsNoRows(fmt.Errorf("read: %w", pgx.ErrNoRows)) || dbx.IsNoRows(errors.New("other")) {
		t.Fatal("IsNoRows is wrong")
	}
}
