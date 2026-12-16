import { describe, expect, test } from "vitest";
import { accounts, categories, makeTx } from "./fixtures";
import { type RowLookup, rowView, ruleView } from "./row";

const lookup: RowLookup = {
    accounts: new Map(accounts.map((a) => [a.id, a])),
    categories: new Map(categories.map((c) => [c.id, c])),
    rules: new Map([
        [
            "r1",
            {
                id: "r1",
                kind: "income",
                amountMinor: 1,
                currencyCode: "INR",
                accountId: "a1",
                payee: "",
                note: "",
                tagIds: [],
                frequency: "monthly",
                nextDueOn: "2027-01-14",
            },
        ],
    ]),
};

describe("rowView", () => {
    test("describes an expense with its category colour and account", () => {
        const row = rowView(
            makeTx({ categoryId: "c-food", amountMinor: 124_000 }),
            lookup,
        );

        expect(row.title).toBe("Swiggy");
        expect(row.subtitle).toBe("Food and drink, HDFC Savings");
        expect(row.amount).toBe("−₹ 1,240.00");
        expect(row.tone).toBe("expense");
        expect(row.color).toBe("var(--c2)");
    });

    test("shows income with a plus and the repeat of its rule", () => {
        const row = rowView(
            makeTx({
                kind: "income",
                amountMinor: 18_500_000,
                payee: "Salary",
                recurringRuleId: "r1",
            }),
            lookup,
        );

        expect(row.amount).toBe("+₹ 1,85,000.00");
        expect(row.tone).toBe("income");
        expect(row.subtitle).toBe("Uncategorized, HDFC Savings, every month");
    });

    test("writes the amount in the currency of the transaction", () => {
        expect(
            rowView(
                makeTx({ amountMinor: 123_456, currencyCode: "USD" }),
                lookup,
            ).amount,
        ).toBe("−$1,234.56");
        expect(
            rowView(
                makeTx({
                    kind: "income",
                    amountMinor: 5_000,
                    currencyCode: "JPY",
                }),
                lookup,
            ).amount,
        ).toBe("+¥5,000");
    });

    test("shows a transfer with both accounts and no sign", () => {
        const row = rowView(
            makeTx({
                kind: "transfer",
                toAccountId: "a2",
                payee: "",
                amountMinor: 500_000,
            }),
            lookup,
        );

        expect(row.title).toBe("Transfer");
        expect(row.subtitle).toBe("Transfer, HDFC Savings to ICICI Credit");
        expect(row.amount).toBe("₹ 5,000.00");
        expect(row.tone).toBe("transfer");
    });

    test("falls back to the category name when there is no payee", () => {
        expect(
            rowView(makeTx({ payee: "", categoryId: "c-rent" }), lookup).title,
        ).toBe("Housing");
    });
});

describe("ruleView", () => {
    test("describes a recurring rule", () => {
        const rule = lookup.rules.get("r1");
        if (!rule) {
            throw new Error("the test rule is missing");
        }

        const view = ruleView(
            { ...rule, payee: "Salary", amountMinor: 18_500_000 },
            lookup,
        );

        expect(view).toEqual({
            title: "Salary",
            subtitle: "every month, HDFC Savings",
            amount: "+\u20b9 1,85,000.00",
            tone: "income",
        });
    });
});
