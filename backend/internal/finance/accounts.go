package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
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

	// CurrencyCode is the ISO 4217 code. Empty means INR.
	CurrencyCode string
}

// checkAccountInput validates an account and returns it with the name trimmed and the currency
// filled in.
func checkAccountInput(in AccountInput) (AccountInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, invalid("The account needs a name.")
	}

	if !in.Kind.valid() {
		return in, invalid("The account kind must be cash, bank, credit_card or wallet.")
	}

	code, err := normalizeCurrencyCode(in.CurrencyCode)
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
	in, err := checkAccountInput(in)
	if err != nil {
		return Account{}, err
	}

	account := Account{Name: in.Name, Kind: in.Kind, CurrencyCode: in.CurrencyCode}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO accounts (workspace_id, name, kind, currency_code)
		VALUES ($1, $2, $3::account_kind, $4) RETURNING id`,
		workspaceID, account.Name, account.Kind, account.CurrencyCode,
	).Scan(&account.ID)
	if isUniqueViolation(err) {
		return Account{}, conflict("An account named %q already exists.", account.Name)
	}

	if err != nil {
		return Account{}, fmt.Errorf("insert the account: %w", err)
	}

	return account, nil
}

// UpdateAccount replaces an account's fields. The currency cannot change once transactions or
// recurring rules use the account, because their amounts are in it and a transfer needs both of
// its accounts in one currency.
func (s *Service) UpdateAccount(ctx context.Context, workspaceID, accountID uuid.UUID, in AccountInput) (Account, error) {
	in, err := checkAccountInput(in)
	if err != nil {
		return Account{}, err
	}

	var currentCurrency string

	err = s.pool.QueryRow(ctx,
		`SELECT currency_code FROM accounts
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		accountID, workspaceID,
	).Scan(&currentCurrency)
	if isNoRows(err) {
		return Account{}, notFound("The account does not exist.")
	}

	if err != nil {
		return Account{}, fmt.Errorf("get the account: %w", err)
	}

	if currentCurrency != in.CurrencyCode {
		inUse, err := s.isAccountInUse(ctx, accountID)
		if err != nil {
			return Account{}, err
		}

		if inUse {
			return Account{}, conflict("The currency cannot change while transactions or recurring rules use the account.")
		}
	}

	account := Account{ID: accountID, Name: in.Name, Kind: in.Kind, CurrencyCode: in.CurrencyCode}

	err = s.pool.QueryRow(ctx,
		`UPDATE accounts SET name = $3, kind = $4::account_kind, currency_code = $5
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		RETURNING id`,
		accountID, workspaceID, account.Name, account.Kind, account.CurrencyCode,
	).Scan(&account.ID)
	if isNoRows(err) {
		return Account{}, notFound("The account does not exist.")
	}

	if isUniqueViolation(err) {
		return Account{}, conflict("An account named %q already exists.", account.Name)
	}

	if err != nil {
		return Account{}, fmt.Errorf("update the account: %w", err)
	}

	return account, nil
}

// DeleteAccount removes an account. An account that transactions or recurring rules use cannot be
// removed, because they would lose their money.
func (s *Service) DeleteAccount(ctx context.Context, workspaceID, accountID uuid.UUID) error {
	found, err := s.exists(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM accounts WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		accountID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !found {
		return notFound("The account does not exist.")
	}

	inUse, err := s.isAccountInUse(ctx, accountID)
	if err != nil {
		return err
	}

	if inUse {
		return conflict("The account still has transactions or recurring rules. Remove or move them first.")
	}

	_, err = s.pool.Exec(ctx,
		`UPDATE accounts SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		accountID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the account: %w", err)
	}

	return nil
}

// isAccountInUse reports whether a transaction or a recurring rule uses the account, as the
// account or as a transfer's target.
func (s *Service) isAccountInUse(ctx context.Context, accountID uuid.UUID) (bool, error) {
	return s.exists(ctx,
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
