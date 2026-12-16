import type { components } from "../api/schema";

/** A place money is kept, such as a bank account or a wallet. */
export type Account = components["schemas"]["Account"];

/** The fields a client sends to create an account or replace one. */
export type AccountInput = components["schemas"]["AccountInput"];

/** What an account is: cash, bank, credit card or wallet. */
export type AccountKind = components["schemas"]["AccountKind"];

/** A group of transactions, such as Groceries, with one of the six chart colors. */
export type Category = components["schemas"]["Category"];

/** The fields a client sends to create a category or replace one. */
export type CategoryInput = components["schemas"]["CategoryInput"];

/** One movement of money: an expense, an income or a transfer between accounts. */
export type Transaction = components["schemas"]["Transaction"];

/** The fields a client sends to create a transaction or replace one. */
export type TransactionInput = components["schemas"]["TransactionInput"];

/** Which way money moved: `expense`, `income` or `transfer`. */
export type TransactionKind = components["schemas"]["TransactionKind"];

/** The fields a bulk edit changes in every picked transaction. */
export type BulkTransactionChanges =
    components["schemas"]["BulkTransactionChanges"];

/** How often a recurring transaction repeats. */
export type Frequency = components["schemas"]["Frequency"];

/** The file attached to a transaction, as a note of its name and size. */
export type Receipt = components["schemas"]["Receipt"];

/** A transaction that repeats, with the date it is next due. */
export type RecurringRule = components["schemas"]["RecurringRule"];

/** What one occurrence of a recurring rule is confirmed with. */
export type RecurringConfirm = components["schemas"]["RecurringConfirm"];

/** The most to spend in a category each calendar month. */
export type Budget = components["schemas"]["Budget"];

/** One day or month of the finance report. */
export type ReportBucket = components["schemas"]["ReportBucket"];

/** The finance report: income and expenses in buckets of a day or a month. */
export type FinanceReport = components["schemas"]["FinanceReport"];

/** A label shared by tasks and transactions. */
export type Tag = components["schemas"]["Tag"];

/** The size of a report bucket. */
export type Granularity = "day" | "month";

/** The outcome of an action: its value on success, or the message to show the user. */
export type Outcome<T> = { ok: true; data: T } | { ok: false; message: string };
