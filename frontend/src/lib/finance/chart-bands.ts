import type { Band, LineDatum } from "@odyssey/mochi/charts/types.ts";
import { formatDay, type IsoDate, parseDate } from "@odyssey/mochi/dates.ts";
import type { CategoryLook } from "./category-color";
import { monthLabel, monthTableLabel } from "./chart-tables";
import { formatMoney } from "./money";
import type {
    CategoryTotal,
    DailyPoint,
    MonthPoint,
    SavedPoint,
    StackedMonth,
} from "./report";

/** The color of an ordinary day column: a light tint of the accent, so today can stand out. */
export const dayColor = "color-mix(in srgb, var(--accent) 38%, var(--surface))";

/** The color of today's column. */
export const todayColor = "var(--accent)";

/** Builds the bands of the daily spending chart. Today is drawn in the full accent color. */
export function dailyBands(points: DailyPoint[], today: IsoDate): Band[] {
    return points.map((point) => ({
        key: point.date,
        label: String(parseDate(point.date).day),
        parts: [
            {
                value: point.expenseMinor,
                color: point.date === today ? todayColor : dayColor,
                isFaded: false,
            },
        ],
        totalLabel: "",
        tooltip: {
            title: formatMoney(point.expenseMinor),
            lines: [formatDay(point.date)],
        },
    }));
}

/** Builds the bands of the income and expenses chart: income in green, expenses beside it. */
export function monthlyBands(
    points: MonthPoint[],
    labelOf: (point: MonthPoint) => string,
): Band[] {
    return points.map((point) => ({
        key: point.start,
        label: labelOf(point),
        parts: [
            {
                value: point.incomeMinor,
                color: "var(--success)",
                isFaded: point.isRunning,
            },
            {
                value: point.expenseMinor,
                color: "var(--c1)",
                isFaded: point.isRunning,
            },
        ],
        totalLabel: "",
        tooltip: {
            title: monthTableLabel(point.start, point.isRunning),
            lines: [
                `Income ${formatMoney(point.incomeMinor)}`,
                `Expenses ${formatMoney(point.expenseMinor)}`,
            ],
        },
    }));
}

/** Builds the bands of the stacked chart, one segment per category, each in its own color. */
export function stackedBands(
    months: StackedMonth[],
    lookOf: (categoryId: string | null) => CategoryLook,
    labelOf: (month: StackedMonth) => string,
): Band[] {
    return months.map((month) => ({
        key: month.start,
        label: labelOf(month),
        parts: month.segments.map((segment) => ({
            value: segment.expenseMinor,
            color: lookOf(segment.categoryId).color,
            isFaded: month.isRunning,
        })),
        totalLabel: formatMoney(month.totalMinor, {
            decimals: false,
            symbol: true,
        }),
        tooltip: {
            title: `${monthTableLabel(month.start, month.isRunning)}: ${formatMoney(month.totalMinor)}`,
            lines: [...month.segments]
                .reverse()
                .map(
                    (segment) =>
                        `${lookOf(segment.categoryId).name} ${formatMoney(segment.expenseMinor)}`,
                ),
        },
    }));
}

/** One category's horizontal bar in the spending by category chart. */
export type CategoryRow = {
    key: string;
    name: string;
    color: string;
    amountMinor: number;
    sharePercent: number;
};

/** Builds the rows of the spending by category chart, each in its category's color. */
export function categoryRows(
    totals: CategoryTotal[],
    lookOf: (categoryId: string | null) => CategoryLook,
): CategoryRow[] {
    return totals.map((total) => {
        const look = lookOf(total.categoryId);

        return {
            key: total.categoryId ?? "none",
            name: look.name,
            color: look.color,
            amountMinor: total.expenseMinor,
            sharePercent: total.sharePercent,
        };
    });
}

/** Builds the points of the running total saved chart. */
export function savedLine(points: SavedPoint[]): LineDatum[] {
    return points.map((point) => ({
        key: point.start,
        value: point.totalMinor,
        label: monthLabel(point.start, point.isRunning),
        valueLabel: formatMoney(point.totalMinor, { decimals: false }),
        tooltip: {
            title: formatMoney(point.totalMinor, { sign: "always" }),
            lines: [
                monthTableLabel(point.start, point.isRunning),
                `${formatMoney(point.netMinor, { sign: "always" })} in the month`,
            ],
        },
        isRunning: point.isRunning,
    }));
}
