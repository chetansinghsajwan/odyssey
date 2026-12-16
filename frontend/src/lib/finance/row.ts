import { lookOf } from "./category-color";
import { formatMoney } from "./money";
import { frequencyLabel } from "./recurring";
import type { Account, Category, RecurringRule, Transaction } from "./types";

/** The data a row needs to describe a transaction in words, indexed by ID. */
export type RowLookup = {
    accounts: Map<string, Account>;
    categories: Map<string, Category>;
    rules: Map<string, RecurringRule>;
};

/** The colour family of an amount: green in, plain out, and neutral for a transfer. */
export type AmountTone = "income" | "expense" | "transfer";

/** What a row of the transaction list shows. */
export type RowView = {
    /** The first line: the payee, or a stand-in when there is none. */
    title: string;

    /** The second line: the category, the account and how often it repeats, separated by commas. */
    subtitle: string;

    /** The amount with its sign, such as `−₹ 500.00`. */
    amount: string;

    tone: AmountTone;

    /** The category color for the badge, or the muted color for a transfer. */
    color: string;

    /** The category name the badge icon is chosen from, empty for a transfer. */
    categoryName: string;
};

/** The name shown for an account that is gone, which only a broken link would cause. */
const unknownAccountName = "Unknown account";

/** Returns the name of an account by ID. */
export function accountName(id: string | undefined, lookup: RowLookup): string {
    return (id && lookup.accounts.get(id)?.name) || unknownAccountName;
}

/**
 * Formats the amount of a transaction or a rule in its own currency: income with a plus, an
 * expense with a minus, a transfer plain.
 */
export function signedAmount(
    tx: Pick<Transaction, "kind" | "amountMinor" | "currencyCode">,
): string {
    const currency = tx.currencyCode;

    if (tx.kind === "income") {
        return formatMoney(tx.amountMinor, { sign: "always", currency });
    }

    if (tx.kind === "expense") {
        return formatMoney(-tx.amountMinor, { currency });
    }

    return formatMoney(tx.amountMinor, { currency });
}

/** Returns how a transaction is shown in a row of the list. */
export function rowView(tx: Transaction, lookup: RowLookup): RowView {
    const rule = tx.recurringRuleId
        ? lookup.rules.get(tx.recurringRuleId)
        : undefined;
    const repeat = rule ? frequencyLabel(rule.frequency) : "";

    if (tx.kind === "transfer") {
        const accounts = `${accountName(tx.accountId, lookup)} to ${accountName(tx.toAccountId, lookup)}`;

        return {
            title: tx.payee || "Transfer",
            subtitle: ["Transfer", accounts, repeat].filter(Boolean).join(", "),
            amount: signedAmount(tx),
            tone: "transfer",
            color: "var(--text-muted)",
            categoryName: "",
        };
    }

    const look = lookOf(tx.categoryId, lookup.categories);

    return {
        title: tx.payee || look.name,
        subtitle: [look.name, accountName(tx.accountId, lookup), repeat]
            .filter(Boolean)
            .join(", "),
        amount: signedAmount(tx),
        tone: tx.kind,
        color: look.color,
        categoryName: look.name,
    };
}

/** What a row of the upcoming recurring transactions shows. */
export type RuleView = {
    title: string;

    /** How often it repeats and where it is paid from. */
    subtitle: string;
    amount: string;
    tone: AmountTone;
};

/** Returns how a recurring rule is shown in the list of what is coming up. */
export function ruleView(rule: RecurringRule, lookup: RowLookup): RuleView {
    const fallback =
        rule.kind === "transfer"
            ? "Transfer"
            : lookOf(rule.categoryId, lookup.categories).name;

    return {
        title: rule.payee || fallback,
        subtitle: `${frequencyLabel(rule.frequency)}, ${accountName(rule.accountId, lookup)}`,
        amount: signedAmount(rule),
        tone: rule.kind,
    };
}
