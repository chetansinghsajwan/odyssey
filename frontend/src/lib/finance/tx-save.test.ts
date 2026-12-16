import { describe, expect, test } from "vitest";
import { type Call, loadReply, makeFinance } from "./fake-server";
import { makeTx } from "./fixtures";
import { saveTransaction } from "./tx-save";

const month = `${new Date().getFullYear()}-${String(new Date().getMonth() + 1).padStart(2, "0")}`;
const input = {
    kind: "expense" as const,
    amountMinor: 100,
    occurredOn: `${month}-02`,
    accountId: "a1",
};
const pdf = new File(["x"], "r.pdf", { type: "application/pdf" });

/** Answers a save: the create succeeds and the receipt call answers as the test says. */
function server(receiptReply: { status: number; body?: unknown }) {
    return (call: Call) => {
        if (call.method === "POST" && call.path.endsWith("/transactions")) {
            return {
                status: 201,
                body: makeTx({ id: "n", occurredOn: input.occurredOn }),
            };
        }
        if (call.path.endsWith("/receipt")) {
            return receiptReply;
        }

        return loadReply([])(call);
    };
}

describe("saveTransaction", () => {
    test("creates the transaction and then uploads the receipt", async () => {
        const receipt = {
            fileName: "r.pdf",
            contentType: "application/pdf",
            sizeBytes: 1,
        };
        const { finance, calls } = makeFinance(
            server({ status: 200, body: makeTx({ id: "n", receipt }) }),
        );

        await finance.load();
        const result = await saveTransaction(
            finance,
            { mode: "create" },
            input,
            { file: pdf, removeExisting: false },
        );

        expect(result).toMatchObject({
            ok: true,
            notice: null,
            tx: { id: "n", receipt },
        });
        expect(
            calls
                .map((call) => `${call.method} ${call.path.split("/").at(-1)}`)
                .slice(-2),
        ).toEqual(["POST transactions", "PUT receipt"]);
    });

    test("keeps the saved transaction and says so when the receipt fails", async () => {
        const { finance } = makeFinance(
            server({ status: 400, body: { message: "too large" } }),
        );

        await finance.load();
        const result = await saveTransaction(
            finance,
            { mode: "create" },
            input,
            { file: pdf, removeExisting: false },
        );

        expect(result).toMatchObject({ ok: true, tx: { id: "n" } });
        expect(result.ok && result.notice).toMatch(
            /saved, but the receipt could not be uploaded: too large/,
        );
    });

    test("returns the message when the transaction is refused and sends no receipt", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.method === "POST"
                ? { status: 400, body: { message: "bad" } }
                : loadReply([])(call),
        );

        await finance.load();
        const result = await saveTransaction(
            finance,
            { mode: "create" },
            input,
            { file: pdf, removeExisting: false },
        );

        expect(result).toEqual({ ok: false, message: "bad" });
        expect(calls.some((call) => call.path.endsWith("/receipt"))).toBe(
            false,
        );
    });

    test("an edit sends the updatedAt of the copy the user opened", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.method === "PUT"
                ? {
                      status: 200,
                      body: makeTx({ occurredOn: input.occurredOn }),
                  }
                : loadReply([])(call),
        );

        await finance.load();
        await saveTransaction(
            finance,
            { mode: "edit", id: "t1", updatedAt: "2026-12-13T10:00:00Z" },
            input,
            { file: null, removeExisting: false },
        );

        expect(JSON.parse(calls.at(-1)?.body ?? "").expectedUpdatedAt).toBe(
            "2026-12-13T10:00:00Z",
        );
    });
});

describe("saveTransaction precision", () => {
    test("echoes the updatedAt string unchanged, microseconds included", async () => {
        const { finance, calls } = makeFinance((call) =>
            call.method === "PUT"
                ? {
                      status: 200,
                      body: makeTx({ occurredOn: input.occurredOn }),
                  }
                : loadReply([])(call),
        );

        await finance.load();
        await saveTransaction(
            finance,
            {
                mode: "edit",
                id: "t1",
                updatedAt: "2026-12-13T10:00:00.654321Z",
            },
            input,
            { file: null, removeExisting: false },
        );

        expect(JSON.parse(calls.at(-1)?.body ?? "").expectedUpdatedAt).toBe(
            "2026-12-13T10:00:00.654321Z",
        );
    });
});
