// Package testdb opens the test database for tests that need a real Postgres.
package testdb

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Open connects to the database named by TEST_DATABASE_URL and closes the pool when the test
// ends. `task test-backend` starts the local Postgres, migrates it and sets the variable. Without
// the variable the test is skipped, with a message that says how to run it.
func Open(t *testing.T) *pgxpool.Pool {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set: run `task test-backend` to start the test database")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("open the test database: %v", err)
	}

	t.Cleanup(pool.Close)

	err = pool.Ping(context.Background())
	if err != nil {
		t.Fatalf("reach the test database: %v", err)
	}

	return pool
}

// UseCurrency sets the currency of a workspace and of all its accounts, so a test that needs one
// currency does not depend on the one a new workspace starts with.
func UseCurrency(t *testing.T, pool *pgxpool.Pool, workspaceID uuid.UUID, currencyCode string) {
	t.Helper()

	for _, statement := range []string{
		`UPDATE workspaces SET currency_code = $2 WHERE id = $1`,
		`UPDATE accounts SET currency_code = $2 WHERE workspace_id = $1`,
	} {
		_, err := pool.Exec(context.Background(), statement, workspaceID, currencyCode)
		if err != nil {
			t.Fatalf("set the currency of workspace %s: %v", workspaceID, err)
		}
	}
}
