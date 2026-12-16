-- +goose Up

-- The currency a new account or budget uses when it names none. A workspace that exists already
-- keeps rupees, because all its data is in rupees, and a workspace made from now on starts in US
-- dollars. Changing it later changes this default only, never an account, budget or transaction.
ALTER TABLE workspaces ADD COLUMN currency_code TEXT NOT NULL DEFAULT 'INR';
ALTER TABLE workspaces ALTER COLUMN currency_code SET DEFAULT 'USD';
ALTER TABLE workspaces
ADD CONSTRAINT workspaces_currency_code_format CHECK (currency_code ~ '^[A-Z]{3}$');

-- +goose Down

ALTER TABLE workspaces DROP CONSTRAINT workspaces_currency_code_format;
ALTER TABLE workspaces DROP COLUMN currency_code;
