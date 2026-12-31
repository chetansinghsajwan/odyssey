import type { IsoDate } from "@odyssey/mochi/dates.ts";
import { formatMoney } from "./money";
import { isRunningMonth } from "./range";
import type { ReportBucket } from "./types";

/** Income, expenses and what is left, over a whole range. */
export type Totals = {
    incomeMinor: number;
    expenseMinor: number;

    /** Income minus expenses. It is negative when more was spent than earned. */
    netMinor: number;

    /** The net as a whole percent of income, or null when there was no income to divide by. */
    savingsRatePercent: number | null;
};

/** Adds up the buckets of a report. */
export function totalsOf(buckets: ReportBucket[]): Totals {
    let incomeMinor = 0;
    let expenseMinor = 0;

    for (const bucket of buckets) {
        incomeMinor += bucket.incomeMinor;
        expenseMinor += bucket.expenseMinor;
    }

    const netMinor = incomeMinor - expenseMinor;

    return {
        incomeMinor,
        expenseMinor,
        netMinor,
        savingsRatePercent:
            incomeMinor > 0 ? Math.round((netMinor * 100) / incomeMinor) : null,
    };
}

/** What one category took over a range, and its share of all expenses. */
export type CategoryTotal = {
    /** The category ID, or null for expenses without a category. */
    categoryId: string | null;
    expenseMinor: number;

    /** The share of all expenses as a whole percent. It is 0 when nothing was spent. */
    sharePercent: number;
};

/** Adds the expenses of every category over the buckets, with the largest first. */
export function categoryTotals(buckets: ReportBucket[]): CategoryTotal[] {
    const sums = new Map<string | null, number>();
    let all = 0;

    for (const bucket of buckets) {
        for (const entry of bucket.expenseByCategory) {
            const key = entry.categoryId ?? null;

            sums.set(key, (sums.get(key) ?? 0) + entry.expenseMinor);
            all += entry.expenseMinor;
        }
    }

    return [...sums.entries()]
        .filter(([, expenseMinor]) => expenseMinor > 0)
        .sort((a, b) => b[1] - a[1])
        .map(([categoryId, expenseMinor]) => ({
            categoryId,
            expenseMinor,
            sharePercent:
                all === 0 ? 0 : Math.round((expenseMinor * 100) / all),
        }));
}

/** One day of the daily spending chart. */
export type DailyPoint = {
    date: IsoDate;
    expenseMinor: number;
};

/**
 * Returns what was spent each day. One category can be left out, so a single large payment such
 * as rent does not hide the small ones. It leaves the others as they are.
 */
export function dailyExpenses(
    buckets: ReportBucket[],
    leftOutCategoryId: string | null,
): DailyPoint[] {
    return buckets.map((bucket) => {
        let expenseMinor = bucket.expenseMinor;

        if (leftOutCategoryId !== null) {
            for (const entry of bucket.expenseByCategory) {
                if (entry.categoryId === leftOutCategoryId) {
                    expenseMinor -= entry.expenseMinor;
                }
            }
        }

        return { date: bucket.start, expenseMinor };
    });
}

/** One month of the income and expenses chart. */
export type MonthPoint = {
    /** The first day of the month. */
    start: IsoDate;
    incomeMinor: number;
    expenseMinor: number;

    /** True while the month is still running, so it is drawn lighter. */
    isRunning: boolean;
};

/** Returns the income and expenses of each month bucket. */
export function monthlyPoints(
    buckets: ReportBucket[],
    today: IsoDate,
): MonthPoint[] {
    return buckets.map((bucket) => ({
        start: bucket.start,
        incomeMinor: bucket.incomeMinor,
        expenseMinor: bucket.expenseMinor,
        isRunning: isRunningMonth(bucket.start, today),
    }));
}

/** One point of the running total of what was saved. */
export type SavedPoint = {
    start: IsoDate;

    /** Income minus expenses in this month alone. */
    netMinor: number;

    /** Everything saved from the start of the range up to the end of this month. */
    totalMinor: number;
    isRunning: boolean;
};

/** Returns the running total of income minus expenses, month by month. */
export function runningTotal(
    buckets: ReportBucket[],
    today: IsoDate,
): SavedPoint[] {
    let totalMinor = 0;

    return buckets.map((bucket) => {
        const netMinor = bucket.incomeMinor - bucket.expenseMinor;
        totalMinor += netMinor;

        return {
            start: bucket.start,
            netMinor,
            totalMinor,
            isRunning: isRunningMonth(bucket.start, today),
        };
    });
}

/** One piece of a stacked column. */
export type StackSegment = {
    categoryId: string | null;
    expenseMinor: number;
};

/** One month of the stacked chart: its pieces, bottom first, and their total. */
export type StackedMonth = {
    start: IsoDate;
    totalMinor: number;
    segments: StackSegment[];
    isRunning: boolean;
};

/**
 * Lists the categories with spending in the buckets, the largest overall first. The stacked chart
 * puts them in this order from the bottom, so the biggest category is the steadiest base.
 */
export function categoryOrder(buckets: ReportBucket[]): (string | null)[] {
    return categoryTotals(buckets).map((total) => total.categoryId);
}

/** Splits each month bucket into one segment per category, in the given order, leaving out zeros. */
export function stackedMonths(
    buckets: ReportBucket[],
    order: (string | null)[],
    today: IsoDate,
): StackedMonth[] {
    return buckets.map((bucket) => {
        const amounts = new Map<string | null, number>();

        for (const entry of bucket.expenseByCategory) {
            const key = entry.categoryId ?? null;

            amounts.set(key, (amounts.get(key) ?? 0) + entry.expenseMinor);
        }

        const segments = order
            .map((categoryId) => ({
                categoryId,
                expenseMinor: amounts.get(categoryId) ?? 0,
            }))
            .filter((segment) => segment.expenseMinor > 0);

        return {
            start: bucket.start,
            totalMinor: segments.reduce(
                (sum, segment) => sum + segment.expenseMinor,
                0,
            ),
            segments,
            isRunning: isRunningMonth(bucket.start, today),
        };
    });
}

/**
 * Writes how an amount compares with the same amount in an earlier span, in whole rupees, such as
 * `₹ 5,210 more than 1 Nov to 14 Nov`. It is null when there is nothing to compare with.
 */
export function compareNote(
    currentMinor: number,
    previous: { minor: number; label: string } | null,
): string | null {
    if (previous === null) {
        return null;
    }

    const difference = currentMinor - previous.minor;

    if (difference === 0) {
        return `Same as ${previous.label}`;
    }

    const size = formatMoney(Math.abs(difference), { decimals: false });

    return `${size} ${difference > 0 ? "more" : "less"} than ${previous.label}`;
}

/** The tiles at the top of the overview. */
export type Kpi = {
    label: string;
    value: string;

    /** The CSS color of the value. */
    color: string;
    note: string;
};

/** Builds the four tiles: income, expenses, net and savings rate. */
export function kpiTiles(
    totals: Totals,
    incomeNote: string | null,
    expenseNote: string | null,
    isRunning: boolean,
): Kpi[] {
    const period = isRunning ? "so far" : "in this period";
    const rate = totals.savingsRatePercent;

    return [
        {
            label: "Income",
            value: formatMoney(totals.incomeMinor),
            color: "var(--success)",
            note: incomeNote ?? `Money in ${period}`,
        },
        {
            label: "Expenses",
            value: formatMoney(totals.expenseMinor),
            color: "var(--text)",
            note: expenseNote ?? `Money out ${period}`,
        },
        {
            label: "Net",
            value: formatMoney(totals.netMinor, { sign: "always" }),
            color: totals.netMinor < 0 ? "var(--danger)" : "var(--text)",
            note:
                totals.netMinor < 0
                    ? `Spent more than earned ${period}`
                    : `Kept ${period}`,
        },
        {
            label: "Savings rate",
            value: rate === null ? "None" : `${rate}%`,
            color: rate !== null && rate < 0 ? "var(--danger)" : "var(--text)",
            note:
                rate === null
                    ? "No income to divide by"
                    : "Net divided by income",
        },
    ];
}
