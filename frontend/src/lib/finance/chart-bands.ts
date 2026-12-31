import { formatDay, type IsoDate, parseDate } from "@odyssey/mochi/dates.ts";
import type { CategoryLook } from "./category-color";
import { monthTableLabel } from "./chart-tables";
import { formatMoney } from "./money";
import type {
    CategoryTotal,
    DailyPoint,
    MonthPoint,
    StackedMonth,
} from "./report";

/** One column of a band: its size, color and what it is called in the tooltip. */
export type BandPart = {
    value: number;
    color: string;

    /** True for a part of a period that is still running, which is drawn lighter. */
    isFaded: boolean;
};

/** The text of a tooltip. */
export type Tooltip = {
    title: string;
    lines: string[];
};

/**
 * One slot of a column chart: a day or a month. The same shape serves the daily columns, the
 * grouped income and expenses columns and the stacked category columns, so one chart component
 * draws all three.
 */
export type Band = {
    key: string;

    /** The label under the band. */
    label: string;
    parts: BandPart[];

    /** A value written above the band, or an empty string for none. */
    totalLabel: string;
    tooltip: Tooltip;
};

/** How the parts of a band are placed: side by side, or one on top of another. */
export type ColumnMode = "grouped" | "stacked";

/** The color of an ordinary day column: a light tint of the accent, so today can stand out. */
export const dayColor = "color-mix(in srgb, var(--accent) 38%, var(--surface))";

/** The color of today's column. */
export const todayColor = "var(--accent)";

/** Returns the largest height the bands reach, in minor units, for sizing the scale. */
export function bandsMax(bands: Band[], mode: ColumnMode): number {
    return bands.reduce((largest, band) => {
        const values = band.parts.map((part) => part.value);
        const height =
            mode === "stacked"
                ? values.reduce((a, b) => a + b, 0)
                : Math.max(0, ...values);

        return Math.max(largest, height);
    }, 0);
}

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
