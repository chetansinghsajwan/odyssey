import { describe, expect, test } from "vitest";
import { parseTxQuery, withTxState } from "./tx-query";

describe("parseTxQuery", () => {
    test("reads none, new, view and edit", () => {
        expect(parseTxQuery(new URLSearchParams(""))).toEqual({ mode: "none" });
        expect(parseTxQuery(new URLSearchParams("new"))).toEqual({
            mode: "new",
        });
        expect(parseTxQuery(new URLSearchParams("tx=abc"))).toEqual({
            mode: "view",
            id: "abc",
        });
        expect(parseTxQuery(new URLSearchParams("tx=abc&edit"))).toEqual({
            mode: "edit",
            id: "abc",
        });
    });

    test("ignores edit without a transaction", () => {
        expect(parseTxQuery(new URLSearchParams("edit"))).toEqual({
            mode: "none",
        });
    });
});

describe("withTxState", () => {
    const url = new URL("http://x.test/finance?q=1&tx=old&edit");

    test("writes each state and keeps other parameters", () => {
        expect(withTxState(url, { mode: "view", id: "n" })).toBe(
            "/finance?q=1&tx=n",
        );
        expect(withTxState(url, { mode: "edit", id: "n" })).toBe(
            "/finance?q=1&tx=n&edit",
        );
        expect(withTxState(url, { mode: "new" })).toBe("/finance?q=1&new");
        expect(withTxState(url, { mode: "none" })).toBe("/finance?q=1");
    });

    test("leaves a bare path when nothing is left", () => {
        expect(
            withTxState(new URL("http://x.test/finance?new"), { mode: "none" }),
        ).toBe("/finance");
    });
});
