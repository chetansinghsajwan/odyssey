-- +goose Up

CREATE TYPE account_kind AS ENUM ('cash', 'bank', 'credit_card', 'wallet');

CREATE TYPE transaction_kind AS ENUM ('expense', 'income', 'transfer');

CREATE TYPE recurring_frequency AS ENUM ('weekly', 'monthly', 'yearly');

-- A place money sits, such as a wallet or a bank account. All its transactions are in its currency.
-- The unique (id, workspace_id) pair lets other tables point at an account together with their own
-- workspace, so a row can never use an account of another workspace.
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    name TEXT NOT NULL,
    kind ACCOUNT_KIND NOT NULL,
    currency_code TEXT NOT NULL DEFAULT 'INR',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT accounts_workspace_key UNIQUE (id, workspace_id),
    CONSTRAINT accounts_currency_code_format CHECK (currency_code ~ '^[A-Z]{3}$')
);

CREATE UNIQUE INDEX accounts_name_key ON accounts (workspace_id, lower(name))
WHERE deleted_at IS NULL;

-- A group of transactions, such as Food and drink. The colour index picks one of the six chart
-- colours, so a category has the same colour in every chart.
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    name TEXT NOT NULL,
    color_index SMALLINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT categories_workspace_key UNIQUE (id, workspace_id),
    CONSTRAINT categories_color_index_range CHECK (color_index BETWEEN 1 AND 6)
);

CREATE UNIQUE INDEX categories_name_key ON categories (workspace_id, lower(name))
WHERE deleted_at IS NULL;

-- A rule that repeats a transaction. Nothing runs by itself: the rule lists the next due date and
-- the user confirms each occurrence into a real transaction, or skips it. anchor_on is the date of
-- the first transaction, so a monthly rule on the 31st goes 31 Jan, 28 Feb, 31 Mar and does not
-- drift to the 28th for good. The amount is the one to repeat, in the account's currency.
CREATE TABLE recurring_rules (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    kind TRANSACTION_KIND NOT NULL,
    amount_minor BIGINT NOT NULL,
    account_id UUID NOT NULL,
    to_account_id UUID,
    category_id UUID,
    payee TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    frequency RECURRING_FREQUENCY NOT NULL,
    anchor_on DATE NOT NULL,
    next_due_on DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT recurring_rules_workspace_key UNIQUE (id, workspace_id),
    CONSTRAINT recurring_rules_account_fkey
        FOREIGN KEY (account_id, workspace_id)
        REFERENCES accounts(id, workspace_id),
    CONSTRAINT recurring_rules_to_account_fkey
        FOREIGN KEY (to_account_id, workspace_id)
        REFERENCES accounts(id, workspace_id),
    CONSTRAINT recurring_rules_category_fkey
        FOREIGN KEY (category_id, workspace_id)
        REFERENCES categories(id, workspace_id),
    CONSTRAINT recurring_rules_amount_range
        CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000),
    CONSTRAINT recurring_rules_transfer_shape CHECK (
        (kind = 'transfer') = (to_account_id IS NOT NULL)
        AND (kind <> 'transfer' OR (category_id IS NULL AND to_account_id <> account_id))
    )
);

CREATE INDEX recurring_rules_next_due_idx ON recurring_rules (workspace_id, next_due_on);
CREATE INDEX recurring_rules_account_id_idx ON recurring_rules (account_id);
CREATE INDEX recurring_rules_to_account_id_idx ON recurring_rules (to_account_id);
CREATE INDEX recurring_rules_category_id_idx ON recurring_rules (category_id);

-- One money movement. The amount is above zero and the kind says which way the money went. An
-- expense takes money out of the account, an income puts it in, and a transfer moves it from
-- account_id to to_account_id in one row, with no category, so it is never income or expense.
-- The two accounts of a transfer must share a currency, which a check cannot see, so the code
-- checks it.
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    kind TRANSACTION_KIND NOT NULL,
    amount_minor BIGINT NOT NULL,
    occurred_on DATE NOT NULL,
    account_id UUID NOT NULL,
    to_account_id UUID,
    category_id UUID,
    payee TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    recurring_rule_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT transactions_workspace_key UNIQUE (id, workspace_id),
    CONSTRAINT transactions_account_fkey
        FOREIGN KEY (account_id, workspace_id)
        REFERENCES accounts(id, workspace_id),
    CONSTRAINT transactions_to_account_fkey
        FOREIGN KEY (to_account_id, workspace_id)
        REFERENCES accounts(id, workspace_id),
    CONSTRAINT transactions_category_fkey
        FOREIGN KEY (category_id, workspace_id)
        REFERENCES categories(id, workspace_id),
    CONSTRAINT transactions_recurring_rule_fkey
        FOREIGN KEY (recurring_rule_id, workspace_id)
        REFERENCES recurring_rules(id, workspace_id),
    CONSTRAINT transactions_amount_range
        CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000),
    CONSTRAINT transactions_transfer_shape CHECK (
        (kind = 'transfer') = (to_account_id IS NOT NULL)
        AND (kind <> 'transfer' OR (category_id IS NULL AND to_account_id <> account_id))
    )
);

CREATE INDEX transactions_list_idx ON transactions (workspace_id, occurred_on DESC, created_at DESC)
WHERE deleted_at IS NULL;
CREATE INDEX transactions_account_id_idx ON transactions (account_id);
CREATE INDEX transactions_to_account_id_idx ON transactions (to_account_id);
CREATE INDEX transactions_category_id_idx ON transactions (category_id);
CREATE INDEX transactions_recurring_rule_id_idx ON transactions (recurring_rule_id);

-- The tags on a transaction. The tag table is the one tasks use.
CREATE TABLE transaction_tags (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    transaction_id UUID NOT NULL REFERENCES transactions(id),
    tag_id UUID NOT NULL REFERENCES tags(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX transaction_tags_key ON transaction_tags (transaction_id, tag_id)
WHERE deleted_at IS NULL;
CREATE INDEX transaction_tags_tag_id_idx ON transaction_tags (tag_id);

-- The tags a recurring rule gives to the transactions made from it.
CREATE TABLE recurring_rule_tags (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    recurring_rule_id UUID NOT NULL REFERENCES recurring_rules(id),
    tag_id UUID NOT NULL REFERENCES tags(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX recurring_rule_tags_key ON recurring_rule_tags (recurring_rule_id, tag_id)
WHERE deleted_at IS NULL;
CREATE INDEX recurring_rule_tags_tag_id_idx ON recurring_rule_tags (tag_id);

-- The receipt file of a transaction, at most one. The file itself is in the receipt store under
-- the id of this row, so the name the user gave is only ever shown and never used as a path.
CREATE TABLE receipts (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    transaction_id UUID NOT NULL,
    file_name TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT receipts_transaction_fkey
        FOREIGN KEY (transaction_id, workspace_id)
        REFERENCES transactions(id, workspace_id),
    CONSTRAINT receipts_size_range CHECK (size_bytes > 0),
    CONSTRAINT receipts_content_type_known CHECK (
        content_type IN ('application/pdf', 'image/jpeg', 'image/png')
    )
);

CREATE UNIQUE INDEX receipts_transaction_key ON receipts (transaction_id)
WHERE deleted_at IS NULL;

-- The most to spend in a category in a calendar month. A category has at most one.
CREATE TABLE budgets (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    category_id UUID NOT NULL,
    amount_minor BIGINT NOT NULL,
    currency_code TEXT NOT NULL DEFAULT 'INR',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT budgets_category_fkey
        FOREIGN KEY (category_id, workspace_id)
        REFERENCES categories(id, workspace_id),
    CONSTRAINT budgets_amount_range CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000),
    CONSTRAINT budgets_currency_code_format CHECK (currency_code ~ '^[A-Z]{3}$')
);

CREATE UNIQUE INDEX budgets_category_key ON budgets (category_id) WHERE deleted_at IS NULL;

CREATE TRIGGER accounts_set_updated_at BEFORE UPDATE ON accounts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER categories_set_updated_at BEFORE UPDATE ON categories
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER recurring_rules_set_updated_at BEFORE UPDATE ON recurring_rules
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER transactions_set_updated_at BEFORE UPDATE ON transactions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER transaction_tags_set_updated_at BEFORE UPDATE ON transaction_tags
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER recurring_rule_tags_set_updated_at BEFORE UPDATE ON recurring_rule_tags
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER receipts_set_updated_at BEFORE UPDATE ON receipts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER budgets_set_updated_at BEFORE UPDATE ON budgets
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A workspace that exists already gets the same presets a new one does: the categories and the
-- Cash account. Keep this list in step with the presets in internal/workspaces/finance.go.
INSERT INTO categories (workspace_id, name, color_index)
SELECT w.id, c.name, c.color_index
FROM workspaces AS w
CROSS JOIN
    unnest(
        ARRAY[
            'Housing',
            'Food and drink',
            'Groceries',
            'Transport',
            'Entertainment',
            'Bills',
            'Income'
        ],
        ARRAY[1, 2, 3, 4, 5, 6, 3]
    ) AS c (name, color_index)
WHERE w.deleted_at IS NULL;

INSERT INTO accounts (workspace_id, name, kind, currency_code)
SELECT w.id, 'Cash' AS name, 'cash' AS kind, 'INR' AS currency_code
FROM workspaces AS w
WHERE w.deleted_at IS NULL;

-- +goose Down

DROP TABLE budgets;
DROP TABLE receipts;
DROP TABLE recurring_rule_tags;
DROP TABLE transaction_tags;
DROP TABLE transactions;
DROP TABLE recurring_rules;
DROP TABLE categories;
DROP TABLE accounts;

DROP TYPE RECURRING_FREQUENCY;
DROP TYPE TRANSACTION_KIND;
DROP TYPE ACCOUNT_KIND;
