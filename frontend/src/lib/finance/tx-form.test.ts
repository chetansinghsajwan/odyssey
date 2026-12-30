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
            "INR",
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

        expect(buildInput(fields, "create", "INR")).toMatchObject({
            input: { repeat: "monthly" },
        });
        expect(buildInput(fields, "edit", "INR")).not.toHaveProperty(
            "input.repeat",
        );
    });

    test("a transfer needs a different target account and sends no category", () => {
        const base = { kind: "transfer", categoryId: "c-food" };

        expect(buildInput(filled(base), "create", "INR")).toMatchObject({
            ok: false,
        });
        expect(
            buildInput(filled({ ...base, toAccountId: "a1" }), "create", "INR"),
        ).toMatchObject({ ok: false });

        const ok = buildInput(
            filled({ ...base, toAccountId: "a2" }),
            "create",
            "INR",
        );

        expect(ok).toMatchObject({ ok: true, input: { toAccountId: "a2" } });
        expect(ok).not.toHaveProperty("input.categoryId");
    });

    test("an expense sends no target account even if one was picked", () => {
        expect(
            buildInput(filled({ toAccountId: "a2" }), "create", "INR"),
        ).not.toHaveProperty("input.toAccountId");
    });

    test("reads the amount in the currency of the account", () => {
        expect(
            buildInput(filled({ amountText: "$12.50" }), "create", "USD"),
        ).toMatchObject({
            ok: true,
            input: { amountMinor: 1_250 },
        });
        expect(
            buildInput(filled({ amountText: "1,200" }), "create", "JPY"),
        ).toMatchObject({
            ok: true,
            input: { amountMinor: 1_200 },
        });
        expect(
            buildInput(filled({ amountText: "1.5" }), "create", "JPY"),
        ).toMatchObject({ ok: false });
    });

    test("sends the project, or none", () => {
        expect(
            buildInput(filled({ projectId: "p1" }), "create", "INR"),
        ).toMatchObject({
            input: { projectId: "p1" },
        });
        expect(buildInput(filled(), "create", "INR")).toMatchObject({
            input: { projectId: undefined },
        });
    });

    test("refuses a bad amount, date or account", () => {
        expect(
            buildInput(filled({ amountText: "" }), "create", "INR"),
        ).toMatchObject({
            ok: false,
        });
        expect(
            buildInput(filled({ amountText: "0" }), "create", "INR"),
        ).toEqual({
            ok: false,
            message: "The amount must be above zero.",
            field: "amount",
        });
        expect(buildInput(filled({ date: "" }), "create", "INR")).toMatchObject(
            {
                ok: false,
                field: "date",
            },
        );
        expect(
            buildInput(filled({ accountId: "" }), "create", "INR"),
        ).toMatchObject({
            ok: false,
            field: "account",
        });
    });
});

describe("filling the form from a transaction", () => {
    test("writes the amount without grouping so that it parses back", () => {
        expect(amountToText(124_050, "INR")).toBe("1240.50");
        expect(amountToText(124_000, "INR")).toBe("1240");
        expect(amountToText(5, "INR")).toBe("0.05");
    });

    test("writes the amount in the digits of the currency", () => {
        expect(amountToText(1_250, "USD")).toBe("12.50");
        expect(amountToText(1_200, "JPY")).toBe("1200");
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
