import type { Account, Category, ReportBucket, Transaction } from "./types";

/** Builds a transaction for a test, an expense of Rs 100 by default. */
export function makeTx(overrides: Partial<Transaction> = {}): Transaction {
    return {
        id: "t1",
        kind: "expense",
        amountMinor: 10_000,
        currencyCode: "INR",
        occurredOn: "2026-12-13",
        accountId: "a1",
        payee: "Swiggy",
        note: "",
        tagIds: [],
        createdAt: "2026-12-13T10:00:00Z",
        updatedAt: "2026-12-13T10:00:00Z",
        ...overrides,
    };
}

/** The accounts of a test workspace. */
export const accounts: Account[] = [
    { id: "a1", name: "HDFC Savings", kind: "bank", currencyCode: "INR" },
    {
        id: "a2",
        name: "ICICI Credit",
        kind: "credit_card",
        currencyCode: "INR",
    },
];

/** The categories of a test workspace. */
export const categories: Category[] = [
    { id: "c-food", name: "Food and drink", colorIndex: 2 },
    { id: "c-rent", name: "Housing", colorIndex: 1 },
];

/** Builds a report bucket for a test. */
export function makeBucket(
    start: string,
    incomeMinor: number,
    byCategory: Record<string, number> = {},
): ReportBucket {
    const entries = Object.entries(byCategory).map(
        ([categoryId, expenseMinor]) => ({
            categoryId: categoryId === "none" ? undefined : categoryId,
            expenseMinor,
        }),
    );

    return {
        start,
        incomeMinor,
        expenseMinor: entries.reduce(
            (sum, entry) => sum + entry.expenseMinor,
            0,
        ),
        expenseByCategory: entries,
    };
}
