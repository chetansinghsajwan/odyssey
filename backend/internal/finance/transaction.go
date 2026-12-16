package finance

import (
	"time"

	"github.com/google/uuid"
)

// TransactionKind says which way money moved in a transaction.
type TransactionKind string

// The kinds of transaction.
const (
	// Expense takes money out of its account.
	Expense TransactionKind = "expense"

	// Income puts money into its account.
	Income TransactionKind = "income"

	// Transfer moves money from one account to another. It is neither income nor expense.
	Transfer TransactionKind = "transfer"
)

// valid reports whether the kind is one of the known kinds.
func (k TransactionKind) valid() bool {
	switch k {
	case Expense, Income, Transfer:
		return true
	}

	return false
}

// Receipt describes the receipt file a transaction carries. The bytes are in the receipt store.
type Receipt struct {
	// FileName is the name the user gave the file. It is only shown, never used as a path.
	FileName string

	// ContentType is application/pdf, image/jpeg or image/png.
	ContentType string

	// SizeBytes is the size of the file.
	SizeBytes int64
}

// Transaction is one money movement. Dates are held as midnight UTC of the calendar date.
type Transaction struct {
	// ID is the transaction's primary key.
	ID uuid.UUID

	// Kind is expense, income or transfer.
	Kind TransactionKind

	// AmountMinor is the amount in minor units, always above zero.
	AmountMinor int64

	// CurrencyCode is the currency of the account.
	CurrencyCode string

	// OccurredOn is the date the money moved.
	OccurredOn time.Time

	// AccountID is the account the money left for an expense or a transfer, or entered for
	// income.
	AccountID uuid.UUID

	// ToAccountID is the account a transfer paid into, or nil for any other kind.
	ToAccountID *uuid.UUID

	// CategoryID is the category, or nil for a transfer or an uncategorized transaction.
	CategoryID *uuid.UUID

	// ProjectID is the project, or nil for a transaction without one.
	ProjectID *uuid.UUID

	// Payee is who was paid or who paid.
	Payee string

	// Note is free text.
	Note string

	// TagIDs are the tags on the transaction.
	TagIDs []uuid.UUID

	// Receipt describes the attached receipt, or is nil when there is none.
	Receipt *Receipt

	// RecurringRuleID is the rule this transaction repeats under, or nil.
	RecurringRuleID *uuid.UUID

	// CreatedAt is when the transaction was created.
	CreatedAt time.Time

	// UpdatedAt is when the transaction last changed.
	UpdatedAt time.Time
}

// TransactionInput is what a client sends to create a transaction or replace all of its fields.
type TransactionInput struct {
	// Kind is expense, income or transfer.
	Kind TransactionKind

	// AmountMinor is the amount in minor units. It must be above zero.
	AmountMinor int64

	// OccurredOn is the date the money moved.
	OccurredOn time.Time

	// AccountID is the account the money left or entered.
	AccountID uuid.UUID

	// ToAccountID is the account a transfer pays into. A transfer needs it and no other kind may
	// have it.
	ToAccountID *uuid.UUID

	// CategoryID is the category, or nil. A transfer has none.
	CategoryID *uuid.UUID

	// ProjectID is the project, or nil. The project must be a live one of the workspace, and may
	// be archived.
	ProjectID *uuid.UUID

	// Payee is who was paid or who paid.
	Payee string

	// Note is free text.
	Note string

	// TagIDs are the tags to put on the transaction.
	TagIDs []uuid.UUID

	// Repeat makes a recurring rule when it is set, on create only. Empty means no repeat.
	Repeat Frequency

	// ExpectedUpdatedAt is the UpdatedAt of the transaction the client edited, on update only.
	// When it is set and the stored value differs, the update fails with a conflict and changes
	// nothing. Nil skips the check.
	ExpectedUpdatedAt *time.Time
}

// TransactionFilter narrows a list of transactions. The date range is required; a zero optional
// field does not filter.
type TransactionFilter struct {
	// From keeps only transactions on or after this date.
	From time.Time

	// To keeps only transactions on or before this date. It must not be before From.
	To time.Time

	// AccountID keeps only transactions that use the account, as the account or as the transfer
	// target.
	AccountID *uuid.UUID

	// CategoryID keeps only transactions in the category.
	CategoryID *uuid.UUID

	// ProjectID keeps only transactions in the project.
	ProjectID *uuid.UUID

	// TagID keeps only transactions that carry the tag.
	TagID *uuid.UUID

	// Kind keeps only transactions of this kind.
	Kind TransactionKind

	// Search keeps only transactions whose payee or note contains the text, ignoring case.
	Search string
}
