import {
    formatDay,
    type IsoDate,
    monthOf,
    monthShortName,
    parseDate,
} from "@odyssey/mochi/dates.ts";
import { budgetProgress } from "./budgets";
import { formatMoney } from "./money";
import type {
    CategoryTotal,
    DailyPoint,
    MonthPoint,
    SavedPoint,
    StackedMonth,
} from "./report";

/** The numbers of a chart as a table, for the Table view of its card. */
export type TableData = {
    headers: string[];

    /** One row per line, with the same number of cells as there are headers. */
    rows: string[][];
};

/** Returns the label of a month column: `Jul`, or `Dec so far` while the month is running. */
export function monthLabel(start: IsoDate, isRunning: boolean): string {
    const name = monthShortName(monthOf(start));

    return isRunning ? `${name} so far` : name;
}

/** Returns the label of a month in a table, with its year: `Dec 2026`, or `Dec 2026 (so far)`. */
export function monthTableLabel(start: IsoDate, isRunning: boolean): string {
    const label = `${monthShortName(monthOf(start))} ${parseDate(start).year}`;

    return isRunning ? `${label} (so far)` : label;
}

/** The table of spending by category. */
export function categoryTable(
    totals: CategoryTotal[],
    nameOf: (categoryId: string | null) => string,
): TableData {
    return {
        headers: ["Category", "Spent", "Share"],
        rows: totals.map((total) => [
            nameOf(total.categoryId),
            formatMoney(total.expenseMinor),
            `${total.sharePercent}%`,
        ]),
    };
}

/** The table of spending by day. */
export function dailyTable(points: DailyPoint[]): TableData {
    return {
        headers: ["Day", "Spent"],
        rows: points.map((point) => [
            formatDay(point.date),
            formatMoney(point.expenseMinor),
        ]),
    };
}

/** The table of income and expenses by month. */
export function monthlyTable(points: MonthPoint[]): TableData {
    return {
        headers: ["Month", "Income", "Expenses", "Net"],
        rows: points.map((point) => [
            monthTableLabel(point.start, point.isRunning),
            formatMoney(point.incomeMinor),
            formatMoney(point.expenseMinor),
            formatMoney(point.incomeMinor - point.expenseMinor, {
                sign: "always",
            }),
        ]),
    };
}

/** The table of the running total saved. */
export function savedTable(points: SavedPoint[]): TableData {
    return {
        headers: ["Month", "Saved in the month", "Total saved"],
        rows: points.map((point) => [
            monthTableLabel(point.start, point.isRunning),
            formatMoney(point.netMinor, { sign: "always" }),
            formatMoney(point.totalMinor, { sign: "always" }),
        ]),
    };
}

/** The table of expenses by category and month, with a column for each category and a total. */
export function stackedTable(
    months: StackedMonth[],
    order: (string | null)[],
    nameOf: (categoryId: string | null) => string,
): TableData {
    return {
        headers: ["Month", ...order.map(nameOf), "Total"],
        rows: months.map((month) => [
            monthTableLabel(month.start, month.isRunning),
            ...order.map((categoryId) =>
                formatMoney(
                    month.segments.find(
                        (segment) => segment.categoryId === categoryId,
                    )?.expenseMinor ?? 0,
                ),
            ),
            formatMoney(month.totalMinor),
        ]),
    };
}

/** One category's budget and spending, for the budgets card and its table. */
export type BudgetLine = {
    categoryId: string;
    name: string;
    spentMinor: number;
    budgetMinor: number;
};

/** The table of budgets. */
export function budgetTable(lines: BudgetLine[]): TableData {
    return {
        headers: ["Category", "Spent", "Budget", "Used"],
        rows: lines.map((line) => [
            line.name,
            formatMoney(line.spentMinor),
            formatMoney(line.budgetMinor),
            `${budgetProgress(line.spentMinor, line.budgetMinor).spentPercent}%`,
        ]),
    };
}
