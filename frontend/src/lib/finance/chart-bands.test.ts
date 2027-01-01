import { bandsMax } from "@odyssey/mochi/charts/geometry.ts";
import { describe, expect, test } from "vitest";
import { lookOf } from "./category-color";
import {
    categoryRows,
    dailyBands,
    dayColor,
    monthlyBands,
    savedLine,
    stackedBands,
    todayColor,
} from "./chart-bands";
import { categories } from "./fixtures";

const looks = new Map(categories.map((c) => [c.id, c]));

describe("dailyBands", () => {
    const bands = dailyBands(
        [
            { date: "2026-12-13", expenseMinor: 355_050 },
            { date: "2026-12-14", expenseMinor: 0 },
        ],
        "2026-12-14",
    );

    test("labels each day by its number and describes it in a tooltip", () => {
        expect(bands[0]?.label).toBe("13");
        expect(bands[0]?.tooltip).toEqual({
            title: "₹ 3,550.50",
            lines: ["Sun 13 Dec"],
        });
    });

    test("draws today in the full accent color", () => {
        expect(bands[0]?.parts[0]?.color).toBe(dayColor);
        expect(bands[1]?.parts[0]?.color).toBe(todayColor);
    });
});

describe("monthlyBands", () => {
    test("pairs income and expenses and fades the running month", () => {
        const [band] = monthlyBands(
            [
                {
                    start: "2026-12-01",
                    incomeMinor: 100,
                    expenseMinor: 50,
                    isRunning: true,
                },
            ],
            () => "Dec so far",
        );

        expect(band?.parts.map((p) => p.isFaded)).toEqual([true, true]);
        expect(band?.tooltip.title).toBe("Dec 2026 (so far)");
        expect(band?.label).toBe("Dec so far");
    });
});

describe("stackedBands", () => {
    const bands = stackedBands(
        [
            {
                start: "2026-11-01",
                totalMinor: 300,
                isRunning: false,
                segments: [
                    { categoryId: "c-rent", expenseMinor: 200 },
                    { categoryId: "c-food", expenseMinor: 100 },
                ],
            },
        ],
        (id) => lookOf(id, looks),
        () => "Nov",
    );

    test("colors each segment by its category and lists the top one first in the tooltip", () => {
        expect(bands[0]?.parts.map((p) => p.color)).toEqual([
            "var(--c1)",
            "var(--c2)",
        ]);
        expect(bands[0]?.tooltip.lines[0]).toMatch(/^Food and drink/);
        expect(bands[0]?.totalLabel).toBe("₹ 3");
    });

    test("measures a stacked band by its total and a grouped band by its tallest part", () => {
        expect(bandsMax(bands, "stacked")).toBe(300);
        expect(bandsMax(bands, "grouped")).toBe(200);
    });
});

describe("categoryRows", () => {
    test("gives each row its category's name and color", () => {
        const rows = categoryRows(
            [
                { categoryId: "c-rent", expenseMinor: 500, sharePercent: 83 },
                { categoryId: null, expenseMinor: 100, sharePercent: 17 },
            ],
            (id) => lookOf(id, looks),
        );

        expect(rows.map((r) => [r.key, r.name, r.color])).toEqual([
            ["c-rent", "Housing", "var(--c1)"],
            ["none", "Uncategorized", "var(--text-muted)"],
        ]);
    });
});

describe("savedLine", () => {
    const line = savedLine([
        {
            start: "2026-11-01",
            netMinor: 500,
            totalMinor: 500,
            isRunning: false,
        },
        {
            start: "2026-12-01",
            netMinor: -200,
            totalMinor: 300,
            isRunning: true,
        },
    ]);

    test("places each month by its running total and marks the running one", () => {
        expect(line.map((point) => point.value)).toEqual([500, 300]);
        expect(line.map((point) => point.label)).toEqual(["Nov", "Dec so far"]);
        expect(line[1]?.isRunning).toBe(true);
        expect(line[1]?.tooltip.lines[1]).toMatch(/in the month$/);
    });
});
