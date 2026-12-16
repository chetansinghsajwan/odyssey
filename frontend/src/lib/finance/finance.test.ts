import { describe, expect, test, vi } from "vitest";
import { createApiClient } from "../api/client";
import { type Call, loadReply, makeFinance, type Reply } from "./fake-server";
import { Finance } from "./finance.svelte";
import { makeTx } from "./fixtures";
import type { RecurringRule, Transaction } from "./types";

describe("load", () => {
    test("reads the lists and the month's transactions", async () => {
        const { finance, calls } = makeFinance(loadReply([makeTx()]));

        await finance.load();

        expect(finance.state).toBe("ready");
        expect(finance.accounts).toHaveLength(2);
        expect(finance.categoriesById.get("c-food")?.name).toBe(
            "Food and drink",
        );
        expect(finance.monthTransactions).toHaveLength(1);

        const list = calls.find((call) => call.path.endsWith("/transactions"));
        expect(list?.search).toMatch(/from=\d{4}-\d{2}-01/);
    });

    test("fails with the server's message", async () => {
        const { finance } = makeFinance(() => ({
            status: 500,
            body: { message: "database down" },
        }));

        await finance.load();

        expect(finance.state).toBe("failed");
        expect(finance.message).toBe("database down");
    });

    test("fails with a message when the server cannot be reached", async () => {
        const finance = new Finance(
            createApiClient("http://api.test", async () => {
                throw new TypeError("offline");
            }),
        );

        await finance.load();

        expect(finance.state).toBe("failed");
        expect(finance.message).toMatch(/Could not reach the server/);
    });
});

describe("transactions", () => {
    test("adds a created transaction to the month where it belongs", async () => {
        const month = currentMonth();
        const created = makeTx({ id: "new", occurredOn: `${month}-20` });
        const { finance } = makeFinance((call) =>
            call.method === "POST"
                ? { status: 201, body: created }
                : loadReply([makeTx({ occurredOn: `${month}-05` })])(call),
        );

        await finance.load();
        const answer = await finance.createTransaction({
            kind: "expense",
            amountMinor: 10_000,
            occurredOn: `${month}-20`,
            accountId: "a1",
        });

        expect(answer.ok).toBe(true);
        expect(finance.monthTransactions.map((tx) => tx.id)).toEqual([
            "new",
            "t1",
        ]);
        expect(finance.lastAccountId).toBe("a1");
    });

    test("keeps a transaction out of the list when it is in another month", async () => {
        const { finance } = makeFinance((call) =>
            call.method === "POST"
                ? {
                      status: 201,
                      body: makeTx({ id: "old", occurredOn: "2001-01-01" }),
                  }
                : loadReply([])(call),
        );

        await finance.load();
        await finance.createTransaction({
            kind: "expense",
            amountMinor: 1,
            occurredOn: "2001-01-01",
            accountId: "a1",
        });

        expect(finance.monthTransactions).toEqual([]);
    });

    test("returns the server's message when a create is refused", async () => {
        const { finance } = makeFinance((call) =>
            call.method === "POST"
                ? { status: 400, body: { message: "pick a category" } }
                : loadReply([])(call),
        );

        await finance.load();
        const answer = await finance.createTransaction({
            kind: "expense",
            amountMinor: 1,
            occurredOn: "2026-12-01",
            accountId: "a1",
        });

        expect(answer).toMatchObject({ ok: false, message: "pick a category" });
    });

    test("removes a deleted transaction", async () => {
        const { finance } = makeFinance((call) =>
            call.method === "DELETE"
                ? { status: 204 }
                : loadReply([makeTx({ occurredOn: `${currentMonth()}-05` })])(
                      call,
                  ),
        );

        await finance.load();
        const answer = await finance.deleteTransaction("t1");

        expect(answer.ok).toBe(true);
        expect(finance.monthTransactions).toEqual([]);
    });
});

describe("bulk edits", () => {
    test("bulkUpdateTransactions stores every changed transaction", async () => {
        const month = currentMonth();
        const changed = [
            makeTx({ id: "t1", categoryId: "c2", occurredOn: `${month}-05` }),
            makeTx({ id: "t2", categoryId: "c2", occurredOn: `${month}-06` }),
        ];
        const { finance, calls } = makeFinance((call) =>
            call.path.endsWith("/transactions/bulk-update")
                ? { status: 200, body: changed }
                : loadReply([
                      makeTx({ id: "t1", occurredOn: `${month}-05` }),
                      makeTx({ id: "t2", occurredOn: `${month}-06` }),
                      makeTx({ id: "t3", occurredOn: `${month}-07` }),
                  ])(call),
        );
        await finance.load();

        const answer = await finance.bulkUpdateTransactions(["t1", "t2"], {
            categoryId: "c2",
        });

        expect(answer.ok).toBe(true);
        expect(JSON.parse(calls.at(-1)?.body ?? "{}")).toEqual({
            ids: ["t1", "t2"],
            changes: { categoryId: "c2" },
        });
        expect(
            finance.monthTransactions.map((tx) => tx.categoryId).toSorted(),
        ).toEqual(["c2", "c2", undefined]);
    });

    test("bulkUpdateTransactions returns the server's message and changes nothing when it is refused", async () => {
        const month = currentMonth();
        const { finance } = makeFinance((call) =>
            call.path.endsWith("/transactions/bulk-update")
                ? {
                      status: 400,
                      body: { message: "A transfer has no category." },
                  }
                : loadReply([makeTx({ id: "t1", occurredOn: `${month}-05` })])(
                      call,
                  ),
        );
        await finance.load();

        const answer = await finance.bulkUpdateTransactions(["t1"], {
            categoryId: "c2",
        });

        expect(answer).toMatchObject({
            ok: false,
            message: "A transfer has no category.",
        });
        expect(finance.monthTransactions[0]?.categoryId).toBeUndefined();
    });

    test("bulkDeleteTransactions removes the deleted ones from the month", async () => {
        const month = currentMonth();
        const { finance } = makeFinance((call) =>
            call.path.endsWith("/transactions/bulk-delete")
                ? { status: 204 }
                : loadReply([
                      makeTx({ id: "t1", occurredOn: `${month}-05` }),
                      makeTx({ id: "t2", occurredOn: `${month}-06` }),
                  ])(call),
        );
        await finance.load();

        const answer = await finance.bulkDeleteTransactions(["t1"]);

        expect(answer.ok).toBe(true);
        expect(finance.monthTransactions.map((tx) => tx.id)).toEqual(["t2"]);
    });
});

describe("receipts", () => {
    test("uploads the raw bytes as an octet stream with the name in the query", async () => {
        const month = currentMonth();
        const { finance, calls } = makeFinance((call) =>
            call.method === "PUT"
                ? {
                      status: 200,
                      body: makeTx({
                          occurredOn: `${month}-05`,
                          receipt: {
                              fileName: "a b.pdf",
                              contentType: "application/pdf",
                              sizeBytes: 3,
                          },
                      }),
                  }
                : loadReply([makeTx({ occurredOn: `${month}-05` })])(call),
        );

        await finance.load();
        const answer = await finance.attachReceipt(
            "t1",
            new File(["abc"], "a b.pdf", { type: "application/pdf" }),
        );

        const put = calls.find((call) => call.method === "PUT");
        expect(answer.ok).toBe(true);
        expect(put?.path).toBe("/workspaces/w1/transactions/t1/receipt");
        expect(put?.search).toBe("?fileName=a%20b.pdf");
        expect(put?.contentType).toBe("application/octet-stream");
        expect(put?.body).toBe("abc");
        expect(finance.transactionById("t1")?.receipt?.fileName).toBe(
            "a b.pdf",
        );
    });

    test("downloads the bytes as a blob", async () => {
        const { finance } = makeFinance((call) =>
            call.path.endsWith("/receipt")
                ? {
                      status: 200,
                      bytes: new Blob(["pdf bytes"], {
                          type: "application/pdf",
                      }),
                  }
                : loadReply([])(call),
        );

        await finance.load();
        const answer = await finance.api.downloadReceipt("t1");

        expect(answer.ok).toBe(true);
        expect(answer.ok && (await answer.data.text())).toBe("pdf bytes");
    });
});

describe("accounts", () => {
    test("shows the server's 409 message when an account is in use", async () => {
        const { finance } = makeFinance((call) =>
            call.method === "DELETE"
                ? {
                      status: 409,
                      body: { message: "HDFC Savings still has transactions" },
                  }
                : loadReply([])(call),
        );

        await finance.load();
        const answer = await finance.deleteAccount("a1");

        expect(answer).toMatchObject({
            ok: false,
            message: "HDFC Savings still has transactions",
        });
        expect(finance.accounts).toHaveLength(2);
    });
});

describe("tags", () => {
    test("reuses a tag with the same name and creates a new one", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.method === "POST"
                ? { status: 201, body: { id: "t2", name: "travel" } }
                : loadReply([])(call),
        );

        await finance.load();
        finance.tags = [{ id: "t1", name: "Food" }];

        expect(await finance.ensureTag(" food ")).toEqual({
            ok: true,
            data: { id: "t1", name: "Food" },
        });
        expect(calls.filter((call) => call.method === "POST")).toHaveLength(0);

        await finance.ensureTag("travel");

        expect(finance.tags.map((tag) => tag.name)).toEqual(["Food", "travel"]);
    });
});

describe("budgets", () => {
    test("replaces a category's budget", async () => {
        const { finance } = makeFinance((call) =>
            call.method === "PUT"
                ? {
                      status: 200,
                      body: {
                          categoryId: "c-food",
                          amountMinor: 800_000,
                          currencyCode: "INR",
                      },
                  }
                : loadReply([])(call),
        );

        await finance.load();
        finance.budgets = [
            { categoryId: "c-food", amountMinor: 1, currencyCode: "INR" },
        ];
        await finance.putBudget("c-food", 800_000);

        expect(finance.budgets).toEqual([
            { categoryId: "c-food", amountMinor: 800_000, currencyCode: "INR" },
        ]);
    });

    test("sends the currency of the budget when one is given", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.method === "PUT"
                ? {
                      status: 200,
                      body: {
                          categoryId: "c-food",
                          amountMinor: 5_000,
                          currencyCode: "USD",
                      },
                  }
                : loadReply([])(call),
        );

        await finance.load();
        await finance.putBudget("c-food", 5_000, "USD");

        expect(JSON.parse(calls.at(-1)?.body ?? "{}")).toEqual({
            amountMinor: 5_000,
            currencyCode: "USD",
        });
        expect(finance.budgets[0]?.currencyCode).toBe("USD");
    });
});

describe("projects", () => {
    test("asks for the transactions of one project", async () => {
        const { finance, calls } = makeFinance(loadReply([]));

        await finance.load();
        await finance.api.listTransactions("2026-12-01", "2026-12-31", "p1");

        expect(calls.at(-1)?.search).toContain("projectId=p1");
        expect(calls.at(-1)?.search).toContain("from=2026-12-01");
    });

    test("leaves the project out of the usual month request", async () => {
        const { finance, calls } = makeFinance(loadReply([]));

        await finance.load();

        expect(
            calls.find((call) => call.path.endsWith("/transactions"))?.search,
        ).not.toContain("projectId");
    });

    test("bulkUpdateTransactions sends a project and clears one", async () => {
        const month = currentMonth();
        const { finance, calls } = makeFinance((call) =>
            call.path.endsWith("/transactions/bulk-update")
                ? {
                      status: 200,
                      body: [makeTx({ id: "t1", occurredOn: `${month}-05` })],
                  }
                : loadReply([
                      makeTx({
                          id: "t1",
                          occurredOn: `${month}-05`,
                          projectId: "p1",
                      }),
                  ])(call),
        );

        await finance.load();
        await finance.bulkUpdateTransactions(["t1"], { clearProject: true });
        await finance.bulkUpdateTransactions(["t1"], { projectId: "p2" });

        const bodies = calls
            .filter((call) => call.path.endsWith("/transactions/bulk-update"))
            .map((call) => JSON.parse(call.body));

        expect(bodies).toEqual([
            { ids: ["t1"], changes: { clearProject: true } },
            { ids: ["t1"], changes: { projectId: "p2" } },
        ]);
        expect(finance.monthTransactions[0]?.projectId).toBeUndefined();
    });
});

/** The month the store starts on, which is the current month. */
function currentMonth(): string {
    const now = new Date();

    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
}

/** Returns a promise and the function that settles it. */
function deferred() {
    let release!: () => void;
    const promise = new Promise<void>((resolve) => (release = resolve));

    return { promise, release };
}

describe("loads that are overtaken", () => {
    test("a load that finishes after a reset leaves the store empty", async () => {
        const hold = deferred();
        const { finance } = makeFinance(
            loadReply([makeTx()]),
            () => hold.promise,
        );

        const pending = finance.load();

        finance.reset();
        hold.release();
        await pending;

        expect(finance.state).toBe("idle");
        expect(finance.accounts).toEqual([]);
        expect(finance.monthTransactions).toEqual([]);
        expect(finance.monthState).toBe("idle");
    });

    test("a month that finishes after a reset leaves the month empty", async () => {
        const hold = deferred();
        const { finance } = makeFinance(loadReply([makeTx()]), (call) =>
            call.path.endsWith("/transactions") ? hold.promise : undefined,
        );

        const pending = finance.load();
        await vi.waitFor(() => expect(finance.monthState).toBe("loading"));

        finance.reset();
        hold.release();
        await pending;

        expect(finance.monthTransactions).toEqual([]);
        expect(finance.monthState).toBe("idle");
    });

    test("an older month that finishes last does not replace the newer one", async () => {
        const hold = deferred();
        const { finance } = makeFinance(
            (call) =>
                call.path.endsWith("/transactions")
                    ? {
                          status: 200,
                          body: [
                              makeTx({
                                  id: call.search.includes("from=2026-10")
                                      ? "old"
                                      : "new",
                              }),
                          ],
                      }
                    : loadReply([])(call),
            (call) =>
                call.search.includes("from=2026-10") ? hold.promise : undefined,
        );
        finance.api.workspaceId = "w1";

        const older = finance.setMonth("2026-10");
        const newer = finance.setMonth("2026-11");

        await newer;
        hold.release();
        await older;

        expect(finance.monthTransactions.map((tx) => tx.id)).toEqual(["new"]);
    });
});

/** Builds a recurring rule due on a date. */
function makeRule(nextDueOn: string): RecurringRule {
    return {
        id: "r1",
        kind: "expense",
        amountMinor: 50_000,
        currencyCode: "INR",
        accountId: "a1",
        payee: "Rent",
        note: "",
        tagIds: [],
        frequency: "monthly",
        nextDueOn,
    };
}

/** Answers the reads of a load, with the rules a test serves. */
function rulesReply(rules: () => RecurringRule[], month: Transaction[] = []) {
    return (call: Call): Reply =>
        call.path.endsWith("/recurring") && call.method === "GET"
            ? { status: 200, body: rules() }
            : loadReply(month)(call);
}

describe("changes that carry what the user saw", () => {
    test("confirming sends the due date of the rule and returns the transaction", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.path.endsWith("/confirm")
                ? { status: 200, body: makeTx({ id: "new" }) }
                : rulesReply(() => [makeRule("2026-12-01")])(call),
        );
        await finance.load();

        const answer = await finance.confirmRule("r1", { amountMinor: 1 });

        expect(answer.ok).toBe(true);
        expect(
            JSON.parse(
                calls.find((c) => c.path.endsWith("/confirm"))?.body ?? "",
            ),
        ).toEqual({
            expectedDueOn: "2026-12-01",
            amountMinor: 1,
        });
    });

    test("a 409 on confirm reloads the rules and shows the changed-elsewhere message", async () => {
        let rules = [makeRule("2026-12-01")];
        const { finance } = makeFinance((call) =>
            call.path.endsWith("/confirm")
                ? { status: 409, body: { message: "The rule moved on." } }
                : rulesReply(() => rules)(call),
        );
        await finance.load();

        rules = [makeRule("2027-01-01")];
        const answer = await finance.confirmRule("r1");

        expect(answer).toEqual({
            ok: false,
            message: "This was changed elsewhere. Reloaded.",
        });
        expect(finance.rules[0]?.nextDueOn).toBe("2027-01-01");
    });

    test("skipping sends the due date, and a 409 reloads the rules", async () => {
        let rules = [makeRule("2026-12-01")];
        const { finance, calls } = makeFinance((call) =>
            call.path.endsWith("/skip")
                ? { status: 409, body: { message: "The rule moved on." } }
                : rulesReply(() => rules)(call),
        );
        await finance.load();

        rules = [makeRule("2027-01-01")];
        const answer = await finance.skipRule("r1");

        expect(
            JSON.parse(calls.find((c) => c.path.endsWith("/skip"))?.body ?? ""),
        ).toEqual({
            expectedDueOn: "2026-12-01",
        });
        expect(answer).toMatchObject({
            ok: false,
            message: "This was changed elsewhere. Reloaded.",
        });
        expect(finance.rules[0]?.nextDueOn).toBe("2027-01-01");
    });

    test("a 409 on a transaction edit reloads the month and shows the changed-elsewhere message", async () => {
        const month = currentMonth();
        let list = [
            makeTx({
                occurredOn: `${month}-05`,
                updatedAt: "2026-12-13T10:00:00Z",
            }),
        ];
        const { finance } = makeFinance((call) =>
            call.method === "PUT"
                ? { status: 409, body: { message: "The transaction changed." } }
                : loadReply(list)(call),
        );
        await finance.load();

        list = [
            makeTx({
                occurredOn: `${month}-05`,
                payee: "Zomato",
                updatedAt: "2026-12-13T11:00:00Z",
            }),
        ];
        const answer = await finance.updateTransaction("t1", {
            kind: "expense",
            amountMinor: 1,
            occurredOn: `${month}-05`,
            accountId: "a1",
            expectedUpdatedAt: "2026-12-13T10:00:00Z",
        });

        expect(answer).toMatchObject({
            ok: false,
            message: "This was changed elsewhere. Reloaded.",
        });
        expect(finance.monthTransactions[0]?.payee).toBe("Zomato");
    });

    test("a saved transaction keeps the updatedAt the server returned", async () => {
        const month = currentMonth();
        const saved = makeTx({
            occurredOn: `${month}-05`,
            updatedAt: "2026-12-14T00:00:00Z",
        });
        const { finance, calls } = makeFinance((call) =>
            call.method === "PUT"
                ? { status: 200, body: saved }
                : loadReply([makeTx({ occurredOn: `${month}-05` })])(call),
        );
        await finance.load();

        await finance.updateTransaction("t1", {
            kind: "expense",
            amountMinor: 1,
            occurredOn: `${month}-05`,
            accountId: "a1",
            expectedUpdatedAt: "2026-12-13T10:00:00Z",
        });

        expect(JSON.parse(calls.at(-1)?.body ?? "").expectedUpdatedAt).toBe(
            "2026-12-13T10:00:00Z",
        );
        expect(finance.monthTransactions[0]?.updatedAt).toBe(
            "2026-12-14T00:00:00Z",
        );
    });
});
