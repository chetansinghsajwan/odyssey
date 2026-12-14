import { describe, expect, test } from "vitest";
import { makeTx } from "./fixtures";
import {
    amountToText,
    buildInput,
    emptyFields,
    fieldsFromTransaction,
} from "./tx-form";

/** A valid expense form. */
function filled(overrides = {}) {
    return {
        ...emptyFields("2026-12-14", "a1"),
        amountText: "1,240.50",
        ...overrides,
    };
}

describe("buildInput", () => {
    test("builds an expense in minor units", () => {
        const result = buildInput(
            filled({ categoryId: "c-food", payee: " Swiggy ", tagIds: ["t1"] }),
            "create",
        );

        expect(result).toEqual({
            ok: true,
            input: {
                kind: "expense",
                amountMinor: 124_050,
                occurredOn: "2026-12-14",
                accountId: "a1",
                payee: "Swiggy",
                note: "",
                tagIds: ["t1"],
                categoryId: "c-food",
            },
        });
    });

    test("sends the repeat only when creating", () => {
        const fields = filled({ repeat: "monthly" });

        expect(buildInput(fields, "create")).toMatchObject({
            input: { repeat: "monthly" },
        });
        expect(buildInput(fields, "edit")).not.toHaveProperty("input.repeat");
    });

    test("a transfer needs a different target account and sends no category", () => {
        const base = { kind: "transfer", categoryId: "c-food" };

        expect(buildInput(filled(base), "create")).toMatchObject({ ok: false });
        expect(
            buildInput(filled({ ...base, toAccountId: "a1" }), "create"),
        ).toMatchObject({ ok: false });

        const ok = buildInput(filled({ ...base, toAccountId: "a2" }), "create");

        expect(ok).toMatchObject({ ok: true, input: { toAccountId: "a2" } });
        expect(ok).not.toHaveProperty("input.categoryId");
    });

    test("an expense sends no target account even if one was picked", () => {
        expect(
            buildInput(filled({ toAccountId: "a2" }), "create"),
        ).not.toHaveProperty("input.toAccountId");
    });

    test("refuses a bad amount, date or account", () => {
        expect(buildInput(filled({ amountText: "" }), "create")).toMatchObject({
            ok: false,
        });
        expect(buildInput(filled({ amountText: "0" }), "create")).toEqual({
            ok: false,
            message: "The amount must be above zero.",
        });
        expect(buildInput(filled({ date: "" }), "create")).toMatchObject({
            ok: false,
        });
        expect(buildInput(filled({ accountId: "" }), "create")).toMatchObject({
            ok: false,
        });
    });
});

describe("filling the form from a transaction", () => {
    test("writes the amount without grouping so that it parses back", () => {
        expect(amountToText(124_050)).toBe("1240.50");
        expect(amountToText(124_000)).toBe("1240");
        expect(amountToText(5)).toBe("0.05");
    });

    test("copies the fields and never repeats", () => {
        const fields = fieldsFromTransaction(
            makeTx({
                kind: "transfer",
                toAccountId: "a2",
                amountMinor: 500,
                tagIds: ["x"],
            }),
        );

        expect(fields).toMatchObject({
            kind: "transfer",
            toAccountId: "a2",
            amountText: "5",
            tagIds: ["x"],
            repeat: "",
        });
    });
});
