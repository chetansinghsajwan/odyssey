import { assert, describe, expect, test } from "vitest";
import { makeTx } from "../finance/fixtures";
import type { Outcome, Transaction } from "../finance/types";
import { CalendarData } from "./data.svelte";

/** A request that stays open until the test answers it. */
function deferred() {
    let answer!: (outcome: Outcome<Transaction[]>) => void;
    const promise = new Promise<Outcome<Transaction[]>>((resolve) => {
        answer = resolve;
    });

    return { promise, answer };
}

/** A fetch that hands out each request in turn, in the order given. */
function inOrder(...requests: ReturnType<typeof deferred>[]) {
    const queue = [...requests];

    return () => {
        const request = queue.shift();

        assert(request, "the test made more requests than it set up");

        return request.promise;
    };
}

const december = { from: "2026-11-30", to: "2027-01-10" };
const january = { from: "2026-12-28", to: "2027-02-07" };

describe("CalendarData", () => {
    test("loads the range", async () => {
        const calls: string[] = [];
        const data = new CalendarData(async (from, to) => {
            calls.push(`${from}..${to}`);

            return { ok: true, data: [makeTx()] };
        });

        await data.load(december);

        expect(calls).toEqual(["2026-11-30..2027-01-10"]);
        expect(data.state).toBe("ready");
        expect(data.transactions).toHaveLength(1);
    });

    test("shows the server's message when the load fails", async () => {
        const data = new CalendarData(async () => ({
            ok: false,
            message: "database down",
        }));

        await data.load(december);

        expect(data.state).toBe("failed");
        expect(data.message).toBe("database down");
    });

    test("drops the answer of a range the person already left", async () => {
        const slow = deferred();
        const fast = deferred();
        const data = new CalendarData(inOrder(slow, fast));

        const first = data.load(december);
        const second = data.load(january);

        fast.answer({ ok: true, data: [makeTx({ id: "new" })] });
        await second;
        slow.answer({ ok: true, data: [makeTx({ id: "old" })] });
        await first;

        expect(data.transactions.map((tx) => tx.id)).toEqual(["new"]);
        expect(data.state).toBe("ready");
    });

    test("drops a failure of a range the person already left", async () => {
        const slow = deferred();
        const fast = deferred();
        const data = new CalendarData(inOrder(slow, fast));

        const first = data.load(december);
        const second = data.load(january);

        fast.answer({ ok: true, data: [] });
        await second;
        slow.answer({ ok: false, message: "late failure" });
        await first;

        expect(data.state).toBe("ready");
        expect(data.message).toBeNull();
    });

    test("reload reads the last range again", async () => {
        const calls: string[] = [];
        const data = new CalendarData(async (from) => {
            calls.push(from);

            return { ok: true, data: [] };
        });

        await data.reload();
        await data.load(december);
        await data.reload();

        expect(calls).toEqual(["2026-11-30", "2026-11-30"]);
    });

    test("forgets everything on reset, and ignores a request still out", async () => {
        const open = deferred();
        const data = new CalendarData(() => open.promise);
        const pending = data.load(december);

        data.reset();
        open.answer({ ok: true, data: [makeTx()] });
        await pending;

        expect(data.transactions).toEqual([]);
        expect(data.state).toBe("idle");
    });
});
