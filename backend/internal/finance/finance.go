// Package finance holds the money data of a workspace: accounts, categories, transactions with
// their receipts and tags, recurring rules, budgets and the report. It talks to the database and
// the receipt store and knows nothing about HTTP. Every method takes the workspace and only
// touches that workspace's rows; the caller has already checked that the user belongs to it.
//
// Money is an integer in minor units (paise for INR) plus a currency code, never a float.
package finance

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// defaultCurrencyCode is the currency of an account or a report that does not name one.
const defaultCurrencyCode = "INR"

// maxAmountMinor is the largest amount a transaction, rule or budget can have: 10^13 minor units,
// or 100 billion rupees. A sum of rows overflows a 64-bit integer only past 10^13 times the number
// of rows, which is about 922,000 rows in one report bucket. The report checks its own additions
// and fails instead of wrapping. The migration has the same limit.
const maxAmountMinor = 10_000_000_000_000

// Service reads and changes a workspace's accounts, categories, transactions, recurring rules and
// budgets, and builds its report.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool

	// receipts holds the receipt files.
	receipts receipts.Store
}

// New returns a Service that uses the pool for rows and the store for receipt files.
func New(pool *pgxpool.Pool, receiptStore receipts.Store) *Service {
	return &Service{pool: pool, receipts: receiptStore}
}
