package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// AccountKind says what sort of account it is.
type AccountKind string

// The kinds of account.
const (
	// AccountCash is cash in hand.
	AccountCash AccountKind = "cash"

	// AccountBank is a bank account.
	AccountBank AccountKind = "bank"

	// AccountCreditCard is a credit card.
	AccountCreditCard AccountKind = "credit_card"

	// AccountWallet is a wallet, such as a UPI wallet.
	AccountWallet AccountKind = "wallet"
)

// valid reports whether the kind is one of the known kinds.
func (k AccountKind) valid() bool {
	switch k {
	case AccountCash, AccountBank, AccountCreditCard, AccountWallet:
		return true
	}

	return false
}

// Account is a place money sits. All its transactions are in its currency.
type Account struct {
	// ID is the account's primary key.
	ID uuid.UUID

	// Name is the name shown to the user.
	Name string

	// Kind is cash, bank, credit_card or wallet.
	Kind AccountKind

	// CurrencyCode is the ISO 4217 code of the account's money, such as INR.
	CurrencyCode string
}

// AccountInput is what a client sends to create an account or replace all of its fields.
type AccountInput struct {
	// Name is the name shown to the user. It must not be empty.
	Name string

	// Kind is cash, bank, credit_card or wallet.
	Kind AccountKind

	// CurrencyCode is the ISO 4217 code. Empty means the workspace's currency.
	CurrencyCode string
}

// checkAccountInput validates an account and returns it with the name trimmed and the currency
// filled in from the workspace when it is empty.
func checkAccountInput(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, in AccountInput) (AccountInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, invalid("The account needs a name.")
	}

	err := checkLength("account name", in.Name, maxNameLength)
	if err != nil {
		return in, err
	}

	if !in.Kind.valid() {
		return in, invalid("The account kind must be cash, bank, credit_card or wallet.")
	}

	code, err := resolveCurrencyCode(ctx, q, workspaceID, in.CurrencyCode)
	if err != nil {
		return in, err
	}

	in.CurrencyCode = code

	return in, nil
}

// ListAccounts returns the workspace's accounts, oldest first.
func (s *Service) ListAccounts(ctx context.Context, workspaceID uuid.UUID) ([]Account, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, kind::text, currency_code
		FROM accounts
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY created_at, id`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the accounts: %w", err)
	}
	defer rows.Close()

	accounts := []Account{}

	for rows.Next() {
		var account Account

		err = rows.Scan(&account.ID, &account.Name, &account.Kind, &account.CurrencyCode)
		if err != nil {
			return nil, fmt.Errorf("read an account: %w", err)
		}

		accounts = append(accounts, account)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the accounts: %w", err)
	}

	return accounts, nil
}

// CreateAccount adds an account to the workspace. Names are unique without regard to case.
func (s *Service) CreateAccount(ctx context.Context, workspaceID uuid.UUID, in AccountInput) (Account, error) {
	in, err := checkAccountInput(ctx, s.pool, workspaceID, in)
	if err != nil {
		return Account{}, err
	}

	account := Account{Name: in.Name, Kind: in.Kind, CurrencyCode: in.CurrencyCode}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO accounts (workspace_id, name, kind, currency_code)
		VALUES ($1, $2, $3::account_kind, $4) RETURNING id`,
		workspaceID, account.Name, account.Kind, account.CurrencyCode,
	).Scan(&account.ID)
	if dbx.IsUniqueViolation(err) {
		return Account{}, conflict("An account named %q already exists.", account.Name)
	}

	if err != nil {
		return Account{}, fmt.Errorf("insert the account: %w", err)
	}

	return account, nil
}

// lockAccount reads an account's currency and locks the row against any change or share lock until
// the database transaction ends, so a writer that checks the account first cannot be overtaken.
// It returns a not-found error when the workspace has no such account.
func lockAccount(ctx context.Context, tx pgx.Tx, workspaceID, accountID uuid.UUID) (string, error) {
	var currencyCode string

	err := tx.QueryRow(ctx,
		`SELECT currency_code FROM accounts
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		FOR UPDATE`,
		accountID, workspaceID,
	).Scan(&currencyCode)
	if dbx.IsNoRows(err) {
		return "", notFound("The account does not exist.")
	}

	if err != nil {
		return "", fmt.Errorf("lock the account: %w", err)
	}

	return currencyCode, nil
}

// UpdateAccount replaces an account's fields. The currency cannot change once transactions or
// recurring rules use the account, because their amounts are in it and a transfer needs both of
// its accounts in one currency.
func (s *Service) UpdateAccount(ctx context.Context, workspaceID, accountID uuid.UUID, in AccountInput) (Account, error) {
	in, err := checkAccountInput(ctx, s.pool, workspaceID, in)
	if err != nil {
		return Account{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, fmt.Errorf("begin the account update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	currentCurrency, err := lockAccount(ctx, tx, workspaceID, accountID)
	if err != nil {
		return Account{}, err
	}

	if currentCurrency != in.CurrencyCode {
		inUse, err := isAccountInUse(ctx, tx, accountID)
		if err != nil {
			return Account{}, err
		}

		if inUse {
			return Account{}, conflict("The currency cannot change while transactions or recurring rules use the account.")
		}
	}

	account := Account{ID: accountID, Name: in.Name, Kind: in.Kind, CurrencyCode: in.CurrencyCode}

	_, err = tx.Exec(ctx,
		`UPDATE accounts SET name = $3, kind = $4::account_kind, currency_code = $5
		WHERE id = $1 AND workspace_id = $2`,
		accountID, workspaceID, account.Name, account.Kind, account.CurrencyCode,
	)
	if dbx.IsUniqueViolation(err) {
		return Account{}, conflict("An account named %q already exists.", account.Name)
	}

	if err != nil {
		return Account{}, fmt.Errorf("update the account: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Account{}, fmt.Errorf("commit the account update: %w", err)
	}

	return account, nil
}

// DeleteAccount removes an account. An account that transactions or recurring rules use cannot be
// removed, because they would lose their money. The account row is locked first, so a transaction
// that is being written for the account either commits before the check, and keeps the account,
// or finds the account gone.
func (s *Service) DeleteAccount(ctx context.Context, workspaceID, accountID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the account delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = lockAccount(ctx, tx, workspaceID, accountID)
	if err != nil {
		return err
	}

	inUse, err := isAccountInUse(ctx, tx, accountID)
	if err != nil {
		return err
	}

	if inUse {
		return conflict("The account still has transactions or recurring rules. Remove or move them first.")
	}

	_, err = tx.Exec(ctx, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, accountID)
	if err != nil {
		return fmt.Errorf("delete the account: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the account delete: %w", err)
	}

	return nil
}

// isAccountInUse reports whether a transaction or a recurring rule uses the account, as the
// account or as a transfer's target.
func isAccountInUse(ctx context.Context, q dbx.Querier, accountID uuid.UUID) (bool, error) {
	return dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM transactions
			WHERE deleted_at IS NULL AND (account_id = $1 OR to_account_id = $1)
		) OR EXISTS (
			SELECT 1 FROM recurring_rules
			WHERE deleted_at IS NULL AND (account_id = $1 OR to_account_id = $1)
		)`,
		accountID,
	)
}
