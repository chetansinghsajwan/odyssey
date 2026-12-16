import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { loadReply, makeFinance } from "./fake-server";
import { Finance } from "./finance.svelte";
import { makeTx } from "./fixtures";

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

        expect(answer).toEqual({ ok: false, message: "pick a category" });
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

        expect(answer).toEqual({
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

        expect(answer).toEqual({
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
});

/** The month the store starts on, which is the current month. */
function currentMonth(): string {
    const now = new Date();

    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
}
