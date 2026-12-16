import type { Client } from "openapi-fetch";
import type { components, paths } from "../api/schema";
import type {
    Account,
    AccountInput,
    Budget,
    BulkTransactionChanges,
    Category,
    CategoryInput,
    FinanceReport,
    Granularity,
    Outcome,
    RecurringConfirm,
    RecurringRule,
    Tag,
    Transaction,
    TransactionInput,
} from "./types";

/** The shape of an API answer, which the typed client returns for every request. */
type Answer<T> = {
    data?: T;
    error?: components["schemas"]["Error"];
    response: Response;
};

/** The message shown when a request fails before the server answers. */
const unreachableMessage =
    "Could not reach the server. Check your connection and try again.";

/** What a report is asked for. */
export type ReportQuery = {
    from: string;
    to: string;
    granularity: Granularity;
    accountId?: string;
    tagId?: string;
};

/**
 * The calls to the finance part of the REST API, for one workspace. Each call returns an outcome
 * with the data, or the message to show the user, and never throws. Keeping the calls here, apart
 * from the state, leaves the state store free of request details.
 */
export class FinanceApi {
    /** The workspace the calls are for. It is set once the workspace is known. */
    workspaceId: string | null = null;

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** Creates the calls on top of a typed API client. */
    constructor(client: Client<paths>) {
        this.#client = client;
    }

    /** Finds the user's personal workspace, which owns the finance data. */
    async findWorkspaceId(): Promise<Outcome<string>> {
        const answer = await this.#run(() => this.#client.GET("/workspaces"));
        if (!answer.ok) {
            return answer;
        }

        const workspace = answer.data[0];
        if (!workspace) {
            return { ok: false, message: "The user has no workspace." };
        }

        return { ok: true, data: workspace.id };
    }

    /** Lists the accounts. */
    listAccounts(): Promise<Outcome<Account[]>> {
        return this.#run(() =>
            this.#client.GET(
                "/workspaces/{workspaceId}/accounts",
                this.#path(),
            ),
        );
    }

    /** Adds an account. */
    createAccount(input: AccountInput): Promise<Outcome<Account>> {
        return this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/accounts", {
                ...this.#path(),
                body: input,
            }),
        );
    }

    /** Replaces all fields of an account. */
    updateAccount(id: string, input: AccountInput): Promise<Outcome<Account>> {
        return this.#run(() =>
            this.#client.PUT("/workspaces/{workspaceId}/accounts/{accountId}", {
                params: {
                    path: { workspaceId: this.#workspace(), accountId: id },
                },
                body: input,
            }),
        );
    }

    /** Removes an account. The server answers 409 while transactions use it. */
    deleteAccount(id: string): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/accounts/{accountId}",
                {
                    params: {
                        path: { workspaceId: this.#workspace(), accountId: id },
                    },
                },
            ),
        );
    }

    /** Lists the categories. */
    listCategories(): Promise<Outcome<Category[]>> {
        return this.#run(() =>
            this.#client.GET(
                "/workspaces/{workspaceId}/categories",
                this.#path(),
            ),
        );
    }

    /** Adds a category. */
    createCategory(input: CategoryInput): Promise<Outcome<Category>> {
        return this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/categories", {
                ...this.#path(),
                body: input,
            }),
        );
    }

    /** Replaces all fields of a category. */
    updateCategory(
        id: string,
        input: CategoryInput,
    ): Promise<Outcome<Category>> {
        return this.#run(() =>
            this.#client.PUT(
                "/workspaces/{workspaceId}/categories/{categoryId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            categoryId: id,
                        },
                    },
                    body: input,
                },
            ),
        );
    }

    /** Removes a category. Its transactions become uncategorized and its budget goes. */
    deleteCategory(id: string): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/categories/{categoryId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            categoryId: id,
                        },
                    },
                },
            ),
        );
    }

    /** Lists the tags. */
    listTags(): Promise<Outcome<Tag[]>> {
        return this.#run(() =>
            this.#client.GET("/workspaces/{workspaceId}/tags", this.#path()),
        );
    }

    /** Adds a tag. */
    createTag(name: string): Promise<Outcome<Tag>> {
        return this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/tags", {
                ...this.#path(),
                body: { name },
            }),
        );
    }

    /** Lists the monthly budgets. */
    listBudgets(): Promise<Outcome<Budget[]>> {
        return this.#run(() =>
            this.#client.GET("/workspaces/{workspaceId}/budgets", this.#path()),
        );
    }

    /** Sets the monthly budget of a category. */
    putBudget(
        categoryId: string,
        amountMinor: number,
    ): Promise<Outcome<Budget>> {
        return this.#run(() =>
            this.#client.PUT("/workspaces/{workspaceId}/budgets/{categoryId}", {
                params: {
                    path: { workspaceId: this.#workspace(), categoryId },
                },
                body: { amountMinor },
            }),
        );
    }

    /** Removes the monthly budget of a category. */
    deleteBudget(categoryId: string): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/budgets/{categoryId}",
                {
                    params: {
                        path: { workspaceId: this.#workspace(), categoryId },
                    },
                },
            ),
        );
    }

    /** Lists the recurring rules, the next due first. */
    listRecurringRules(): Promise<Outcome<RecurringRule[]>> {
        return this.#run(() =>
            this.#client.GET(
                "/workspaces/{workspaceId}/recurring",
                this.#path(),
            ),
        );
    }

    /** Turns the next due occurrence of a rule into a transaction. */
    confirmRecurringRule(
        ruleId: string,
        changes: RecurringConfirm = {},
    ): Promise<Outcome<Transaction>> {
        return this.#run(() =>
            this.#client.POST(
                "/workspaces/{workspaceId}/recurring/{ruleId}/confirm",
                {
                    params: {
                        path: { workspaceId: this.#workspace(), ruleId },
                    },
                    body: changes,
                },
            ),
        );
    }

    /** Skips the next due occurrence of a rule. */
    skipRecurringRule(ruleId: string): Promise<Outcome<RecurringRule>> {
        return this.#run(() =>
            this.#client.POST(
                "/workspaces/{workspaceId}/recurring/{ruleId}/skip",
                {
                    params: {
                        path: { workspaceId: this.#workspace(), ruleId },
                    },
                },
            ),
        );
    }

    /** Lists the transactions on or between two dates, newest first. */
    listTransactions(
        from: string,
        to: string,
    ): Promise<Outcome<Transaction[]>> {
        return this.#run(() =>
            this.#client.GET("/workspaces/{workspaceId}/transactions", {
                params: {
                    path: { workspaceId: this.#workspace() },
                    query: { from, to },
                },
            }),
        );
    }

    /** Returns one transaction. */
    getTransaction(id: string): Promise<Outcome<Transaction>> {
        return this.#run(() =>
            this.#client.GET(
                "/workspaces/{workspaceId}/transactions/{transactionId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                    },
                },
            ),
        );
    }

    /** Adds a transaction, and a recurring rule when the input repeats. */
    createTransaction(input: TransactionInput): Promise<Outcome<Transaction>> {
        return this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/transactions", {
                ...this.#path(),
                body: input,
            }),
        );
    }

    /** Replaces all fields of a transaction. */
    updateTransaction(
        id: string,
        input: TransactionInput,
    ): Promise<Outcome<Transaction>> {
        return this.#run(() =>
            this.#client.PUT(
                "/workspaces/{workspaceId}/transactions/{transactionId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                    },
                    body: input,
                },
            ),
        );
    }

    /** Changes the same fields of many transactions, all or nothing. */
    bulkUpdateTransactions(
        ids: string[],
        changes: BulkTransactionChanges,
    ): Promise<Outcome<Transaction[]>> {
        return this.#run(() =>
            this.#client.POST(
                "/workspaces/{workspaceId}/transactions/bulk-update",
                { ...this.#path(), body: { ids, changes } },
            ),
        );
    }

    /** Removes many transactions and their receipts, all or nothing. */
    bulkDeleteTransactions(ids: string[]): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.POST(
                "/workspaces/{workspaceId}/transactions/bulk-delete",
                { ...this.#path(), body: { ids } },
            ),
        );
    }

    /** Removes a transaction and its receipt. */
    deleteTransaction(id: string): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/transactions/{transactionId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                    },
                },
            ),
        );
    }

    /**
     * Attaches a file as the receipt of a transaction. The file goes up as the raw request body
     * with the type `application/octet-stream`, because the server finds the real type from the
     * bytes. It is not JSON, and the file's name travels in the query.
     */
    putReceipt(id: string, file: File): Promise<Outcome<Transaction>> {
        return this.#run(() =>
            this.#client.PUT(
                "/workspaces/{workspaceId}/transactions/{transactionId}/receipt",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                        query: { fileName: file.name },
                    },
                    // The generated type says string for a binary body, and a File is sent as it is.
                    body: file as unknown as string,
                    bodySerializer: (body) => body as BodyInit,
                    headers: { "Content-Type": "application/octet-stream" },
                },
            ),
        );
    }

    /** Removes the receipt of a transaction. */
    deleteReceipt(id: string): Promise<Outcome<null>> {
        return this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/transactions/{transactionId}/receipt",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                    },
                },
            ),
        );
    }

    /**
     * Downloads the receipt bytes. The client sends the bearer token with the request, so the file
     * is fetched here and shown from an object URL, and the token never appears in a URL.
     */
    async downloadReceipt(id: string): Promise<Outcome<Blob>> {
        try {
            const { data, error, response } = await this.#client.GET(
                "/workspaces/{workspaceId}/transactions/{transactionId}/receipt",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspace(),
                            transactionId: id,
                        },
                    },
                    parseAs: "blob",
                },
            );

            if (response.ok && data instanceof Blob) {
                return { ok: true, data };
            }

            return {
                ok: false,
                message:
                    (error as { message?: string } | undefined)?.message ??
                    failureMessage(response),
            };
        } catch (error) {
            console.error("the receipt request failed", error);

            return { ok: false, message: unreachableMessage };
        }
    }

    /** Totals income and expenses over a range, in buckets of a day or a month. */
    getReport(query: ReportQuery): Promise<Outcome<FinanceReport>> {
        return this.#run(() =>
            this.#client.GET("/workspaces/{workspaceId}/finance/report", {
                params: {
                    path: { workspaceId: this.#workspace() },
                    query: {
                        from: query.from,
                        to: query.to,
                        granularity: query.granularity,
                        accountId: query.accountId,
                        tagId: query.tagId,
                    },
                },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.workspaceId === null) {
            throw new Error("the finance workspace is not loaded yet");
        }

        return this.workspaceId;
    }

    /** Returns the request options for a call that has only the workspace in its path. */
    #path() {
        return { params: { path: { workspaceId: this.#workspace() } } };
    }

    /** Sends a request and turns its answer into an outcome with the body. */
    async #run<T>(request: () => Promise<Answer<T>>): Promise<Outcome<T>> {
        try {
            const { data, error, response } = await request();

            if (data !== undefined) {
                return { ok: true, data };
            }

            return {
                ok: false,
                message: error?.message ?? failureMessage(response),
            };
        } catch (error) {
            console.error("the request failed", error);

            return { ok: false, message: unreachableMessage };
        }
    }

    /** Sends a request whose success has no body, such as a delete. */
    async #runEmpty(
        request: () => Promise<Answer<unknown>>,
    ): Promise<Outcome<null>> {
        try {
            const { error, response } = await request();

            if (response.ok) {
                return { ok: true, data: null };
            }

            return {
                ok: false,
                message: error?.message ?? failureMessage(response),
            };
        } catch (error) {
            console.error("the request failed", error);

            return { ok: false, message: unreachableMessage };
        }
    }
}

/** Describes a failed answer that came without an error message. */
function failureMessage(response: Response): string {
    return `The server answered ${response.status}. Try again.`;
}
