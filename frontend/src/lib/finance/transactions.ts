import type { IsoDate } from "@odyssey/mochi/dates.ts";
import type { Transaction, TransactionKind } from "./types";

/** The filters on the transaction list. An empty string means "any". */
export type TransactionFilters = {
    accountId: string;
    categoryId: string;
    projectId: string;
    tagId: string;
    kind: TransactionKind | "";
    search: string;
};

/** The filters with nothing selected. */
export const noFilters: TransactionFilters = {
    accountId: "",
    categoryId: "",
    projectId: "",
    tagId: "",
    kind: "",
    search: "",
};

/** Returns true when any filter is set. */
export function hasFilters(filters: TransactionFilters): boolean {
    return (
        filters.accountId !== "" ||
        filters.categoryId !== "" ||
        filters.projectId !== "" ||
        filters.tagId !== "" ||
        filters.kind !== "" ||
        filters.search.trim() !== ""
    );
}

/**
 * Keeps the transactions that match every filter. An account matches a transaction that uses it
 * as the account or as the transfer target, and a search matches the payee or the note, ignoring
 * case. The order is kept.
 */
export function filterTransactions(
    transactions: Transaction[],
    filters: TransactionFilters,
): Transaction[] {
    const search = filters.search.trim().toLowerCase();

    return transactions.filter((tx) => {
        if (
            filters.accountId !== "" &&
            tx.accountId !== filters.accountId &&
            tx.toAccountId !== filters.accountId
        ) {
            return false;
        }

        if (filters.categoryId !== "" && tx.categoryId !== filters.categoryId) {
            return false;
        }

        if (filters.projectId !== "" && tx.projectId !== filters.projectId) {
            return false;
        }

        if (filters.tagId !== "" && !tx.tagIds.includes(filters.tagId)) {
            return false;
        }

        if (filters.kind !== "" && tx.kind !== filters.kind) {
            return false;
        }

        if (
            search !== "" &&
            !tx.payee.toLowerCase().includes(search) &&
            !tx.note.toLowerCase().includes(search)
        ) {
            return false;
        }

        return true;
    });
}

/** The transactions of one day with what came in and went out that day. */
export type DayGroup = {
    date: IsoDate;
    transactions: Transaction[];

    /** The income of the day, in minor units. */
    incomeMinor: number;

    /** The expenses of the day, in minor units. Transfers are not counted. */
    expenseMinor: number;
};

/**
 * Returns the income and expenses of some transactions. Transfers move money, so they are left
 * out. Amounts of different currencies cannot be added, so with a `currency` only the transactions
 * in it are counted.
 */
export function sumTransactions(
    transactions: Transaction[],
    currency?: string,
): {
    incomeMinor: number;
    expenseMinor: number;
    netMinor: number;
} {
    let incomeMinor = 0;
    let expenseMinor = 0;

    for (const tx of transactions) {
        if (currency !== undefined && tx.currencyCode !== currency) {
            continue;
        }

        if (tx.kind === "income") {
            incomeMinor += tx.amountMinor;
        }
        if (tx.kind === "expense") {
            expenseMinor += tx.amountMinor;
        }
    }

    return { incomeMinor, expenseMinor, netMinor: incomeMinor - expenseMinor };
}

/**
 * Groups transactions by day, the latest day first. Within a day the given order is kept, which is
 * the order the API sends: newest first.
 */
export function groupByDay(
    transactions: Transaction[],
    currency?: string,
): DayGroup[] {
    const groups = new Map<IsoDate, Transaction[]>();

    for (const tx of transactions) {
        const day = groups.get(tx.occurredOn);

        if (day) {
            day.push(tx);
        } else {
            groups.set(tx.occurredOn, [tx]);
        }
    }

    return [...groups.entries()]
        .sort(([a], [b]) => (a < b ? 1 : a > b ? -1 : 0))
        .map(([date, list]) => ({
            date,
            transactions: list,
            ...sumTransactions(list, currency),
        }));
}

/** What the header of a day shows: a label and an amount, or nothing for a day of transfers only. */
export type DayTotal =
    | { kind: "net"; minor: number }
    | { kind: "spent"; minor: number }
    | { kind: "none" };

/**
 * Chooses the total shown on a day. A day with income shows the net, so a salary day reads as
 * money gained. Any other day shows what was spent.
 */
export function dayTotal(group: DayGroup): DayTotal {
    if (group.incomeMinor > 0) {
        return { kind: "net", minor: group.incomeMinor - group.expenseMinor };
    }

    if (group.expenseMinor > 0) {
        return { kind: "spent", minor: group.expenseMinor };
    }

    return { kind: "none" };
}

/**
 * Returns what was spent in each category, by category ID. Transactions without one go under null.
 * With a `currency`, only expenses in it are counted.
 */
export function spentByCategory(
    transactions: Transaction[],
    currency?: string,
): Map<string | null, number> {
    const spent = new Map<string | null, number>();

    for (const tx of transactions) {
        if (tx.kind !== "expense") {
            continue;
        }

        if (currency !== undefined && tx.currencyCode !== currency) {
            continue;
        }

        const key = tx.categoryId ?? null;
        spent.set(key, (spent.get(key) ?? 0) + tx.amountMinor);
    }

    return spent;
}

/** What one payee took in a set of transactions. */
export type PayeeStats = {
    count: number;
    totalMinor: number;
    averageMinor: number;
};

/**
 * Totals the transactions of one payee of the same kind, ignoring case and surrounding space.
 * It is for the note on the detail panel, which is cheap because the month is already loaded.
 * The average is rounded to a whole minor unit. A blank payee has no stats.
 */
export function payeeStats(
    transactions: Transaction[],
    payee: string,
    kind: TransactionKind,
): PayeeStats | null {
    const name = payee.trim().toLowerCase();
    if (name === "") {
        return null;
    }

    const matching = transactions.filter(
        (tx) => tx.kind === kind && tx.payee.trim().toLowerCase() === name,
    );
    const totalMinor = matching.reduce((sum, tx) => sum + tx.amountMinor, 0);

    return {
        count: matching.length,
        totalMinor,
        averageMinor:
            matching.length === 0
                ? 0
                : Math.round(totalMinor / matching.length),
    };
}

/** Returns true when a transaction falls on or between two dates. */
export function isBetween(
    tx: Transaction,
    from: IsoDate,
    to: IsoDate,
): boolean {
    return tx.occurredOn >= from && tx.occurredOn <= to;
}

/**
 * Returns the list with a transaction added where it belongs: before the transactions of the same
 * day, because the newest on a day comes first, and after those of later days. The list is not
 * changed.
 */
export function insertNewest(
    list: Transaction[],
    tx: Transaction,
): Transaction[] {
    const index = list.findIndex((other) => other.occurredOn <= tx.occurredOn);

    if (index === -1) {
        return [...list, tx];
    }

    return [...list.slice(0, index), tx, ...list.slice(index)];
}
