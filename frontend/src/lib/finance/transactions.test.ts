import { describe, expect, test } from "vitest";
import { makeTx } from "./fixtures";
import {
    type DayGroup,
    dayTotal,
    filterTransactions,
    groupByDay,
    hasFilters,
    insertNewest,
    noFilters,
    payeeStats,
    spentByCategory,
    sumTransactions,
} from "./transactions";

describe("filterTransactions", () => {
    const list = [
        makeTx({
            id: "1",
            accountId: "a1",
            categoryId: "c-food",
            payee: "Swiggy",
        }),
        makeTx({
            id: "2",
            kind: "income",
            accountId: "a2",
            payee: "Salary",
            note: "December",
        }),
        makeTx({
            id: "3",
            kind: "transfer",
            accountId: "a1",
            toAccountId: "a2",
            payee: "",
        }),
        makeTx({
            id: "4",
            tagIds: ["tag-1"],
            payee: "Chai Point",
            note: "Team dinner",
        }),
    ];

    const ids = (filters: Partial<typeof noFilters>) =>
        filterTransactions(list, { ...noFilters, ...filters }).map(
            (tx) => tx.id,
        );

    test("filters by project", () => {
        const projectList = [
            makeTx({ id: "1", projectId: "p1" }),
            makeTx({ id: "2", projectId: "p2" }),
            makeTx({ id: "3" }),
        ];
        const only = (projectId: string) =>
            filterTransactions(projectList, { ...noFilters, projectId }).map(
                (tx) => tx.id,
            );

        expect(only("p1")).toEqual(["1"]);
        expect(only("p2")).toEqual(["2"]);
        expect(only("")).toEqual(["1", "2", "3"]);
        expect(hasFilters({ ...noFilters, projectId: "p1" })).toBe(true);
    });

    test("sums and groups count one currency when asked", () => {
        const mixed = [
            makeTx({
                id: "1",
                kind: "income",
                amountMinor: 500,
                currencyCode: "USD",
            }),
            makeTx({ id: "2", amountMinor: 200, currencyCode: "USD" }),
            makeTx({ id: "3", amountMinor: 70_000, currencyCode: "INR" }),
        ];

        expect(sumTransactions(mixed, "USD")).toEqual({
            incomeMinor: 500,
            expenseMinor: 200,
            netMinor: 300,
        });
        expect(sumTransactions(mixed, "INR").expenseMinor).toBe(70_000);
        expect(sumTransactions(mixed).expenseMinor).toBe(70_200);
        expect(groupByDay(mixed, "USD")[0]?.expenseMinor).toBe(200);
        expect(spentByCategory(mixed, "USD").get(null)).toBe(200);
    });

    test("keeps everything when no filter is set", () => {
        expect(ids({})).toEqual(["1", "2", "3", "4"]);
        expect(hasFilters(noFilters)).toBe(false);
    });

    test("matches an account as the account or as the transfer target", () => {
        expect(ids({ accountId: "a2" })).toEqual(["2", "3"]);
    });

    test("filters by category, tag and kind", () => {
        expect(ids({ categoryId: "c-food" })).toEqual(["1"]);
        expect(ids({ tagId: "tag-1" })).toEqual(["4"]);
        expect(ids({ kind: "income" })).toEqual(["2"]);
    });

    test("searches the payee and the note, ignoring case", () => {
        expect(ids({ search: "swig" })).toEqual(["1"]);
        expect(ids({ search: "TEAM" })).toEqual(["4"]);
        expect(hasFilters({ ...noFilters, search: " " })).toBe(false);
    });

    test("combines filters", () => {
        expect(ids({ accountId: "a1", kind: "expense" })).toEqual(["1", "4"]);
    });
});

describe("grouping by day", () => {
    const list = [
        makeTx({
            id: "1",
            occurredOn: "2026-12-14",
            kind: "income",
            amountMinor: 18_500_000,
        }),
        makeTx({ id: "2", occurredOn: "2026-12-14", amountMinor: 50_000 }),
        makeTx({ id: "3", occurredOn: "2026-12-13", amountMinor: 124_000 }),
        makeTx({ id: "4", occurredOn: "2026-12-13", amountMinor: 231_050 }),
        makeTx({
            id: "5",
            occurredOn: "2026-12-12",
            kind: "transfer",
            toAccountId: "a2",
        }),
    ];

    test("puts the latest day first and keeps the order within a day", () => {
        const groups = groupByDay(list);

        expect(groups.map((g) => g.date)).toEqual([
            "2026-12-14",
            "2026-12-13",
            "2026-12-12",
        ]);
        expect(groups[1]?.transactions.map((tx) => tx.id)).toEqual(["3", "4"]);
    });

    test("shows the net for a day with income and what was spent otherwise", () => {
        const [salaryDay, spendDay, transferDay] = groupByDay(list) as [
            DayGroup,
            DayGroup,
            DayGroup,
        ];

        expect(dayTotal(salaryDay)).toEqual({
            kind: "net",
            minor: 18_450_000,
        });
        expect(dayTotal(spendDay)).toEqual({ kind: "spent", minor: 355_050 });
        expect(dayTotal(transferDay)).toEqual({ kind: "none" });
    });

    test("leaves transfers out of the sums", () => {
        expect(sumTransactions(list)).toEqual({
            incomeMinor: 18_500_000,
            expenseMinor: 405_050,
            netMinor: 18_094_950,
        });
    });
});

describe("spentByCategory", () => {
    test("adds expenses by category and groups the rest under null", () => {
        const spent = spentByCategory([
            makeTx({ categoryId: "c-food", amountMinor: 100 }),
            makeTx({ categoryId: "c-food", amountMinor: 250 }),
            makeTx({ amountMinor: 7 }),
            makeTx({ kind: "income", categoryId: "c-food", amountMinor: 999 }),
        ]);

        expect(spent.get("c-food")).toBe(350);
        expect(spent.get(null)).toBe(7);
    });
});

describe("payeeStats", () => {
    const list = [
        makeTx({ payee: "Swiggy", amountMinor: 100_000 }),
        makeTx({ payee: " swiggy ", amountMinor: 50_001 }),
        makeTx({ payee: "Swiggy", kind: "income", amountMinor: 9 }),
        makeTx({ payee: "Zomato", amountMinor: 1 }),
    ];

    test("totals the payee's transactions of the same kind", () => {
        expect(payeeStats(list, "Swiggy", "expense")).toEqual({
            count: 2,
            totalMinor: 150_001,
            averageMinor: 75_001,
        });
    });

    test("has nothing for a blank payee", () => {
        expect(payeeStats(list, "  ", "expense")).toBeNull();
    });
});

describe("insertNewest", () => {
    const list = [
        makeTx({ id: "a", occurredOn: "2026-12-14" }),
        makeTx({ id: "b", occurredOn: "2026-12-13" }),
    ];

    test("adds a transaction before the others of its day", () => {
        const next = insertNewest(
            list,
            makeTx({ id: "n", occurredOn: "2026-12-13" }),
        );

        expect(next.map((tx) => tx.id)).toEqual(["a", "n", "b"]);
    });

    test("adds a latest or oldest transaction at the ends", () => {
        expect(
            insertNewest(list, makeTx({ id: "n", occurredOn: "2026-12-20" }))[0]
                ?.id,
        ).toBe("n");
        expect(
            insertNewest(
                list,
                makeTx({ id: "n", occurredOn: "2026-12-01" }),
            ).at(-1)?.id,
        ).toBe("n");
    });
});
