-- +goose Up

-- The largest amount drops from 10^15 to 10^13 minor units, so the sum of a report bucket cannot
-- overflow a 64-bit integer. The new checks are NOT VALID: they apply to every new and changed row
-- but do not scan the existing rows, so a row above the new limit cannot make this migration
-- fail. Such a row stays as it is, and the next change to it must bring it under the limit.
ALTER TABLE transactions DROP CONSTRAINT transactions_amount_range;
ALTER TABLE transactions
ADD CONSTRAINT transactions_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 10000000000000) NOT VALID;

ALTER TABLE recurring_rules DROP CONSTRAINT recurring_rules_amount_range;
ALTER TABLE recurring_rules
ADD CONSTRAINT recurring_rules_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 10000000000000) NOT VALID;

ALTER TABLE budgets DROP CONSTRAINT budgets_amount_range;
ALTER TABLE budgets
ADD CONSTRAINT budgets_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 10000000000000) NOT VALID;

-- +goose Down

ALTER TABLE transactions DROP CONSTRAINT transactions_amount_range;
ALTER TABLE transactions
ADD CONSTRAINT transactions_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000);

ALTER TABLE recurring_rules DROP CONSTRAINT recurring_rules_amount_range;
ALTER TABLE recurring_rules
ADD CONSTRAINT recurring_rules_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000);

ALTER TABLE budgets DROP CONSTRAINT budgets_amount_range;
ALTER TABLE budgets
ADD CONSTRAINT budgets_amount_range
    CHECK (amount_minor > 0 AND amount_minor <= 1000000000000000);
