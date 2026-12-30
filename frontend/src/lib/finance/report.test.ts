import { describe, expect, test } from "vitest";
import { makeBucket } from "./fixtures";
import {
    categoryOrder,
    categoryTotals,
    compareNote,
    dailyExpenses,
    kpiTiles,
    monthlyPoints,
    runningTotal,
    stackedMonths,
    totalsOf,
} from "./report";

const days = [
    makeBucket("2026-12-12", 0, { "c-rent": 3_500_000, "c-food": 80_000 }),
    makeBucket("2026-12-13", 0, { "c-food": 124_000, none: 1_000 }),
    makeBucket("2026-12-14", 18_500_000, {}),
];

describe("totalsOf", () => {
    test("adds the buckets and works out net and the savings rate", () => {
        expect(totalsOf(days)).toEqual({
            incomeMinor: 18_500_000,
            expenseMinor: 3_705_000,
            netMinor: 14_795_000,
            savingsRatePercent: 80,
        });
    });

    test("has no savings rate without income", () => {
        expect(
            totalsOf([makeBucket("2026-12-01", 0, { "c-food": 5 })])
                .savingsRatePercent,
        ).toBeNull();
    });

    test("allows a negative savings rate", () => {
        expect(
            totalsOf([makeBucket("2026-12-01", 100, { "c-food": 150 })])
                .savingsRatePercent,
        ).toBe(-50);
    });
});

describe("categoryTotals", () => {
    test("sorts by size, groups uncategorized and works out whole percent shares", () => {
        const totals = categoryTotals(days);

        expect(totals.map((t) => t.categoryId)).toEqual([
            "c-rent",
            "c-food",
            null,
        ]);
        expect(totals[0]?.sharePercent).toBe(94);
        expect(totals[1]).toMatchObject({
            expenseMinor: 204_000,
            sharePercent: 6,
        });
    });

    test("is empty when nothing was spent", () => {
        expect(categoryTotals([makeBucket("2026-12-01", 5)])).toEqual([]);
    });
});

describe("dailyExpenses", () => {
    test("keeps every day", () => {
        expect(dailyExpenses(days, null).map((p) => p.expenseMinor)).toEqual([
            3_580_000, 125_000, 0,
        ]);
    });

    test("leaves one category out", () => {
        expect(
            dailyExpenses(days, "c-rent").map((p) => p.expenseMinor),
        ).toEqual([80_000, 125_000, 0]);
    });
});

describe("month series", () => {
    const months = [
        makeBucket("2026-10-01", 20_000_000, { "c-rent": 3_500_000 }),
        makeBucket("2026-11-01", 18_500_000, {
            "c-rent": 3_500_000,
            "c-food": 500_000,
        }),
        makeBucket("2026-12-01", 18_500_000, { "c-rent": 3_500_000 }),
    ];

    test("marks the month that is still running", () => {
        expect(
            monthlyPoints(months, "2026-12-14").map((p) => p.isRunning),
        ).toEqual([false, false, true]);
    });

    test("runs the total saved", () => {
        expect(
            runningTotal(months, "2026-12-14").map((p) => p.totalMinor),
        ).toEqual([16_500_000, 31_000_000, 46_000_000]);
    });

    test("stacks segments in the category order and drops zeros", () => {
        const order = categoryOrder(months);
        const stacked = stackedMonths(months, order, "2026-12-14");

        expect(order).toEqual(["c-rent", "c-food"]);
        expect(stacked[0]?.segments).toEqual([
            { categoryId: "c-rent", expenseMinor: 3_500_000 },
        ]);
        expect(stacked[1]).toMatchObject({
            totalMinor: 4_000_000,
            isRunning: false,
        });
        expect(stacked[2]?.isRunning).toBe(true);
    });
});

describe("compareNote", () => {
    const previous = { minor: 4_351_000, label: "1 Nov to 14 Nov" };

    test("says more or less in whole rupees", () => {
        expect(compareNote(4_872_000, previous)).toBe(
            "₹ 5,210 more than 1 Nov to 14 Nov",
        );
        expect(compareNote(4_000_000, previous)).toBe(
            "₹ 3,510 less than 1 Nov to 14 Nov",
        );
        expect(compareNote(4_351_000, previous)).toBe(
            "Same as 1 Nov to 14 Nov",
        );
        expect(compareNote(1, null)).toBeNull();
    });
});

describe("kpiTiles", () => {
    test("builds four tiles", () => {
        const tiles = kpiTiles(totalsOf(days), null, "note", true);

        expect(tiles.map((t) => t.label)).toEqual([
            "Income",
            "Expenses",
            "Net",
            "Savings rate",
        ]);
        expect(tiles[2]?.value).toBe("+₹ 1,47,950.00");
        expect(tiles[3]?.value).toBe("80%");
        expect(tiles[1]?.note).toBe("note");
    });

    test("shows a loss in red", () => {
        const tiles = kpiTiles(
            totalsOf([makeBucket("2026-12-01", 100, { "c-food": 300 })]),
            null,
            null,
            false,
        );

        expect(tiles[2]?.color).toBe("var(--danger)");
    });
});
