import {
    type IsoMonth,
    monthEnd,
    monthOf,
    monthStart,
    todayDate,
} from "@odyssey/mochi/dates.ts";
import type { Client } from "openapi-fetch";
import { staleMessage } from "../api/errors";
import type { paths } from "../api/schema";
import { FinanceApi, type ReportQuery } from "./api";
import { indexRules } from "./recurring";
import type { RowLookup } from "./row";
import {
    filterTransactions,
    insertNewest,
    isBetween,
    noFilters,
    type TransactionFilters,
} from "./transactions";
import type {
    Account,
    AccountInput,
    Budget,
    BulkTransactionChanges,
    Category,
    CategoryInput,
    FinanceReport,
    Outcome,
    RecurringConfirm,
    RecurringRule,
    Tag,
    Transaction,
    TransactionInput,
} from "./types";

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/**
 * The finance data of the signed-in user's workspace and the actions on it: the accounts,
 * categories, tags, budgets and recurring rules, and the transactions of the month being looked
 * at. Components read the lists and call the methods. Every action returns an outcome, and a
 * component shows its message where the user is working.
 */
export class Finance {
    /** The accounts. */
    accounts = $state<Account[]>([]);

    /** The categories. */
    categories = $state<Category[]>([]);

    /** The tags. */
    tags = $state<Tag[]>([]);

    /** The monthly budgets, one per category at most. */
    budgets = $state<Budget[]>([]);

    /** The recurring rules, the next due first. */
    rules = $state<RecurringRule[]>([]);

    /** Where loading the lists above is. */
    state = $state<LoadState>("idle");

    /** The message about a failed load, or null. */
    message = $state<string | null>(null);

    /** A note about something that half worked, such as a receipt that did not upload, or null. */
    notice = $state<string | null>(null);

    /** The month the transaction list shows, as `YYYY-MM`. */
    month = $state<IsoMonth>(monthOf(todayDate()));

    /** Every transaction of that month, newest first. Filters are applied on top of it. */
    monthTransactions = $state<Transaction[]>([]);

    /** Where loading the month is. */
    monthState = $state<LoadState>("idle");

    /** The message about a failed month load, or null. */
    monthMessage = $state<string | null>(null);

    /** The filters on the transaction list. */
    filters = $state<TransactionFilters>({ ...noFilters });

    /** True while the filters are unfolded on a phone, where the top bar's filters button folds them. */
    areFiltersOpen = $state(false);

    /** The account the last transaction was made in, which the next new one starts with. */
    lastAccountId = $state("");

    /** The accounts by ID. */
    accountsById = $derived(new Map(this.accounts.map((a) => [a.id, a])));

    /** The categories by ID. */
    categoriesById = $derived(new Map(this.categories.map((c) => [c.id, c])));

    /** The recurring rules by ID. */
    rulesById = $derived(indexRules(this.rules));

    /** What a row needs to describe a transaction in words. */
    lookup = $derived<RowLookup>({
        accounts: this.accountsById,
        categories: this.categoriesById,
        rules: this.rulesById,
    });

    /** The transactions of the month that pass the filters. */
    visibleTransactions = $derived(
        filterTransactions(this.monthTransactions, this.filters),
    );

    /** The calls to the API. */
    readonly api: FinanceApi;

    /** Counts the loads of the lists, so an answer that arrives after a newer load or a reset is dropped. */
    #loads = 0;

    /** Counts the loads of the month, for the same reason. */
    #monthLoads = 0;

    /** Counts the loads of the rules, for the same reason. */
    #ruleLoads = 0;

    /** Creates a store that talks to the API through the client. */
    constructor(client: Client<paths>) {
        this.api = new FinanceApi(client);
    }

    /** Forgets everything, for when the user signs out. */
    reset(): void {
        this.#loads++;
        this.#monthLoads++;
        this.#ruleLoads++;
        this.api.workspaceId = null;
        this.accounts = [];
        this.categories = [];
        this.tags = [];
        this.budgets = [];
        this.rules = [];
        this.monthTransactions = [];
        this.state = "idle";
        this.monthState = "idle";
        this.message = null;
        this.monthMessage = null;
        this.notice = null;
        this.filters = { ...noFilters };
        this.areFiltersOpen = false;
    }

    /** Loads the workspace's finance lists and the current month's transactions. */
    async load(): Promise<void> {
        const request = ++this.#loads;

        this.state = "loading";
        this.message = null;

        const workspace = await this.api.findWorkspaceId();

        if (request !== this.#loads) {
            return;
        }

        if (!workspace.ok) {
            this.#failLoad(workspace.message);

            return;
        }

        this.api.workspaceId = workspace.data;

        const [accounts, categories, tags, budgets, rules] = await Promise.all([
            this.api.listAccounts(),
            this.api.listCategories(),
            this.api.listTags(),
            this.api.listBudgets(),
            this.api.listRecurringRules(),
        ]);

        if (request !== this.#loads) {
            return;
        }

        if (
            !accounts.ok ||
            !categories.ok ||
            !tags.ok ||
            !budgets.ok ||
            !rules.ok
        ) {
            const failed = [accounts, categories, tags, budgets, rules].find(
                (r) => !r.ok,
            );

            this.#failLoad(
                failed && !failed.ok
                    ? failed.message
                    : "Could not load finance.",
            );

            return;
        }

        this.accounts = accounts.data;
        this.categories = categories.data;
        this.tags = tags.data;
        this.budgets = budgets.data;
        this.rules = rules.data;
        this.state = "ready";

        await this.loadMonth();
    }

    /** Loads the transactions of the month being looked at. */
    async loadMonth(): Promise<void> {
        const month = this.month;
        const request = ++this.#monthLoads;

        this.monthState = "loading";
        this.monthMessage = null;

        const answer = await this.api.listTransactions(
            monthStart(month),
            monthEnd(month),
        );

        // The user may have moved to another month, or signed out, while this one loaded.
        if (request !== this.#monthLoads) {
            return;
        }

        if (!answer.ok) {
            this.monthState = "failed";
            this.monthMessage = answer.message;

            return;
        }

        this.monthTransactions = answer.data;
        this.monthState = "ready";
    }

    /** Shows another month. */
    async setMonth(month: IsoMonth): Promise<void> {
        this.month = month;

        await this.loadMonth();
    }

    /** Replaces the filters on the list. */
    setFilters(filters: TransactionFilters): void {
        this.filters = filters;
    }

    /** Returns a transaction of the loaded month by ID, or undefined. */
    transactionById(id: string): Transaction | undefined {
        return this.monthTransactions.find((tx) => tx.id === id);
    }

    /** Returns a transaction from the loaded month, or asks the server when it is in another month. */
    async fetchTransaction(id: string): Promise<Outcome<Transaction>> {
        const loaded = this.transactionById(id);

        if (loaded) {
            return { ok: true, data: loaded };
        }

        return this.api.getTransaction(id);
    }

    /** Adds a transaction. A repeat also makes a rule, so the rules are loaded again. */
    async createTransaction(
        input: TransactionInput,
    ): Promise<Outcome<Transaction>> {
        const answer = await this.api.createTransaction(input);
        if (!answer.ok) {
            return answer;
        }

        this.lastAccountId = answer.data.accountId;
        this.#store(answer.data);

        if (input.repeat) {
            await this.reloadRules();
        }

        return answer;
    }

    /** Replaces a transaction. */
    async updateTransaction(
        id: string,
        input: TransactionInput,
    ): Promise<Outcome<Transaction>> {
        const answer = await this.api.updateTransaction(id, input);
        if (answer.ok) {
            this.#store(answer.data);

            return answer;
        }

        if (answer.status === 409 && input.expectedUpdatedAt) {
            await this.loadMonth();

            return { ok: false, message: staleMessage };
        }

        return answer;
    }

    /** Removes a transaction. */
    async deleteTransaction(id: string): Promise<Outcome<null>> {
        const answer = await this.api.deleteTransaction(id);
        if (answer.ok) {
            this.monthTransactions = this.monthTransactions.filter(
                (tx) => tx.id !== id,
            );
        }

        return answer;
    }

    /** Changes the same fields of many transactions. Nothing changes when it fails. */
    async bulkUpdateTransactions(
        ids: string[],
        changes: BulkTransactionChanges,
    ): Promise<Outcome<Transaction[]>> {
        const answer = await this.api.bulkUpdateTransactions(ids, changes);
        if (answer.ok) {
            for (const tx of answer.data) {
                this.#store(tx);
            }
        }

        return answer;
    }

    /** Removes many transactions. Nothing is removed when it fails. */
    async bulkDeleteTransactions(ids: string[]): Promise<Outcome<null>> {
        const answer = await this.api.bulkDeleteTransactions(ids);
        if (answer.ok) {
            const gone = new Set(ids);

            this.monthTransactions = this.monthTransactions.filter(
                (tx) => !gone.has(tx.id),
            );
        }

        return answer;
    }

    /** Attaches a receipt file to a transaction. */
    async attachReceipt(id: string, file: File): Promise<Outcome<Transaction>> {
        const answer = await this.api.putReceipt(id, file);
        if (answer.ok) {
            this.#store(answer.data);
        }

        return answer;
    }

    /** Removes the receipt of a transaction. */
    async removeReceipt(id: string): Promise<Outcome<null>> {
        const answer = await this.api.deleteReceipt(id);
        if (!answer.ok) {
            return answer;
        }

        this.monthTransactions = this.monthTransactions.map((tx) =>
            tx.id === id ? { ...tx, receipt: undefined } : tx,
        );

        return answer;
    }

    /** Turns the next due occurrence of a rule into a transaction. */
    async confirmRule(
        ruleId: string,
        changes: RecurringConfirm = {},
    ): Promise<Outcome<Transaction>> {
        const expectedDueOn = this.rulesById.get(ruleId)?.nextDueOn;
        const answer = await this.api.confirmRecurringRule(ruleId, {
            expectedDueOn,
            ...changes,
        });
        if (!answer.ok) {
            return this.#staleRules(answer, expectedDueOn);
        }

        this.#store(answer.data);
        await this.reloadRules();

        return answer;
    }

    /** Skips the next due occurrence of a rule. */
    async skipRule(ruleId: string): Promise<Outcome<RecurringRule>> {
        const expectedDueOn = this.rulesById.get(ruleId)?.nextDueOn;
        const answer = await this.api.skipRecurringRule(ruleId, expectedDueOn);
        if (!answer.ok) {
            return this.#staleRules(answer, expectedDueOn);
        }

        await this.reloadRules();

        return answer;
    }

    /** Loads the recurring rules again. */
    async reloadRules(): Promise<void> {
        const request = ++this.#ruleLoads;
        const answer = await this.api.listRecurringRules();

        if (request !== this.#ruleLoads) {
            return;
        }

        if (!answer.ok) {
            this.notice = `Could not refresh the repeating transactions: ${answer.message}`;

            return;
        }

        this.rules = answer.data;
    }

    /** Returns the tag with this name, ignoring case, creating it when there is none. */
    async ensureTag(name: string): Promise<Outcome<Tag>> {
        const wanted = name.trim();
        const existing = this.tags.find(
            (tag) => tag.name.toLowerCase() === wanted.toLowerCase(),
        );

        if (existing) {
            return { ok: true, data: existing };
        }

        const answer = await this.api.createTag(wanted);
        if (answer.ok) {
            this.tags = [...this.tags, answer.data].sort((a, b) =>
                a.name.localeCompare(b.name),
            );
        }

        return answer;
    }

    /** Adds an account. */
    async createAccount(input: AccountInput): Promise<Outcome<Account>> {
        const answer = await this.api.createAccount(input);
        if (answer.ok) {
            this.accounts = [...this.accounts, answer.data];
        }

        return answer;
    }

    /** Replaces an account's fields. */
    async updateAccount(
        id: string,
        input: AccountInput,
    ): Promise<Outcome<Account>> {
        const answer = await this.api.updateAccount(id, input);
        if (answer.ok) {
            this.accounts = this.accounts.map((a) =>
                a.id === id ? answer.data : a,
            );
        }

        return answer;
    }

    /** Removes an account. The server refuses while transactions use it, and says so. */
    async deleteAccount(id: string): Promise<Outcome<null>> {
        const answer = await this.api.deleteAccount(id);
        if (answer.ok) {
            this.accounts = this.accounts.filter((a) => a.id !== id);
        }

        return answer;
    }

    /** Adds a category. */
    async createCategory(input: CategoryInput): Promise<Outcome<Category>> {
        const answer = await this.api.createCategory(input);
        if (answer.ok) {
            this.categories = [...this.categories, answer.data];
        }

        return answer;
    }

    /** Replaces a category's fields. */
    async updateCategory(
        id: string,
        input: CategoryInput,
    ): Promise<Outcome<Category>> {
        const answer = await this.api.updateCategory(id, input);
        if (answer.ok) {
            this.categories = this.categories.map((c) =>
                c.id === id ? answer.data : c,
            );
        }

        return answer;
    }

    /**
     * Removes a category. Its transactions become uncategorized and its budget goes, so the
     * budgets and the month are loaded again.
     */
    async deleteCategory(id: string): Promise<Outcome<null>> {
        const answer = await this.api.deleteCategory(id);
        if (!answer.ok) {
            return answer;
        }

        this.categories = this.categories.filter((c) => c.id !== id);
        this.budgets = this.budgets.filter((b) => b.categoryId !== id);
        await this.loadMonth();

        return answer;
    }

    /** Sets the monthly budget of a category, in the given currency or the workspace's. */
    async putBudget(
        categoryId: string,
        amountMinor: number,
        currencyCode?: string,
    ): Promise<Outcome<Budget>> {
        const answer = await this.api.putBudget(
            categoryId,
            amountMinor,
            currencyCode,
        );
        if (!answer.ok) {
            return answer;
        }

        this.budgets = [
            ...this.budgets.filter((b) => b.categoryId !== categoryId),
            answer.data,
        ];

        return answer;
    }

    /** Removes the monthly budget of a category. */
    async deleteBudget(categoryId: string): Promise<Outcome<null>> {
        const answer = await this.api.deleteBudget(categoryId);
        if (answer.ok) {
            this.budgets = this.budgets.filter(
                (b) => b.categoryId !== categoryId,
            );
        }

        return answer;
    }

    /** Asks for a report. The charts and the budgets page keep the answer themselves. */
    getReport(query: ReportQuery): Promise<Outcome<FinanceReport>> {
        return this.api.getReport(query);
    }

    /**
     * Puts a transaction the server returned into the month's list: replaced where it is, or
     * added when it is new, and dropped when its date moved out of the month.
     */
    #store(tx: Transaction): void {
        const rest = this.monthTransactions.filter(
            (other) => other.id !== tx.id,
        );
        const isInMonth = isBetween(
            tx,
            monthStart(this.month),
            monthEnd(this.month),
        );

        if (!isInMonth) {
            this.monthTransactions = rest;

            return;
        }

        const existing = this.monthTransactions.findIndex(
            (other) => other.id === tx.id,
        );

        if (existing !== -1) {
            const dateChanged =
                this.monthTransactions[existing]?.occurredOn !== tx.occurredOn;

            if (!dateChanged) {
                this.monthTransactions = this.monthTransactions.map((other) =>
                    other.id === tx.id ? tx : other,
                );

                return;
            }
        }

        this.monthTransactions = insertNewest(rest, tx);
    }

    /**
     * Returns a failed answer for a rule. When the server says the rule is due on another date
     * than the one sent, the rules are loaded again and the message says so.
     */
    async #staleRules<T>(
        answer: Extract<Outcome<T>, { ok: false }>,
        expectedDueOn: string | undefined,
    ): Promise<Outcome<T>> {
        if (answer.status !== 409 || !expectedDueOn) {
            return answer;
        }

        await this.reloadRules();

        return { ok: false, message: staleMessage };
    }

    /** Records a failed load. */
    #failLoad(message: string): void {
        this.state = "failed";
        this.message = message;
    }
}
