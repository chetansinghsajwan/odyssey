import {
    addMonths,
    daysBetween,
    formatDayMonth,
    formatMonth,
    type IsoDate,
    type IsoMonth,
    monthEnd,
    monthOf,
    monthShortName,
    monthStart,
    parseDate,
} from "@odyssey/mochi/dates.ts";
import { pad } from "@odyssey/mochi/pad.ts";
import type { Granularity } from "./types";

/** The length of period the charts show. */
export type RangeKind = "month" | "six-months" | "year" | "custom";

/** What the user picked on the range switch. */
export type RangeChoice = {
    kind: RangeKind;

    /** The last month of a month, six month or year range. */
    anchor: IsoMonth;

    /** The first date of a custom range. */
    customFrom: IsoDate;

    /** The last date of a custom range. */
    customTo: IsoDate;
};

/** Which set of charts a range shows: one month in days, or a longer time in months. */
export type ChartView = "overview" | "trends";

/** The dates and shape of the report a range asks for. */
export type ReportRange = {
    /** The first date asked for. */
    from: IsoDate;

    /** The last date asked for. It is never after today, because the future has no data. */
    to: IsoDate;

    /** The last date of the whole period, which is after `to` while the period is running. */
    periodEnd: IsoDate;

    granularity: Granularity;
    view: ChartView;

    /** The title of the period, such as `December 2026` or `Jul to Dec 2026`. */
    title: string;

    /** True when the period is wholly in the future or a custom range runs backwards. */
    isEmpty: boolean;

    /** True while the last day of the period is still to come. */
    isRunning: boolean;
};

/** The longest custom range, in days, that is drawn by day. A longer one is drawn by month. */
const dayChartDayLimit = 62;

/** How many months each kind of range covers. */
const monthCounts: Record<Exclude<RangeKind, "custom">, number> = {
    month: 1,
    "six-months": 6,
    year: 12,
};

/** Starts a range choice on a month, with a custom range of that whole month. */
export function startingChoice(month: IsoMonth): RangeChoice {
    return {
        kind: "month",
        anchor: month,
        customFrom: monthStart(month),
        customTo: monthEnd(month),
    };
}

/** Writes the title of a run of months, such as `Jul to Dec 2026` or `Dec 2025 to Nov 2026`. */
function monthSpanTitle(first: IsoMonth, last: IsoMonth): string {
    const firstYear = parseDate(monthStart(first)).year;
    const lastYear = parseDate(monthStart(last)).year;

    if (first === last) {
        return `${monthShortName(first)} ${firstYear}`;
    }

    if (firstYear === lastYear) {
        return `${monthShortName(first)} to ${monthShortName(last)} ${lastYear}`;
    }

    return `${monthShortName(first)} ${firstYear} to ${monthShortName(last)} ${lastYear}`;
}

/** Works out the dates, bucket size and title of a range as of today. */
export function computeRange(choice: RangeChoice, today: IsoDate): ReportRange {
    if (choice.kind === "custom") {
        const { customFrom: from, customTo: periodEnd } = choice;
        const to = periodEnd < today ? periodEnd : today;
        const granularity: Granularity =
            from <= periodEnd &&
            daysBetween(from, periodEnd) + 1 > dayChartDayLimit
                ? "month"
                : "day";

        return {
            from,
            to,
            periodEnd,
            granularity,
            view: granularity === "day" ? "overview" : "trends",
            title: `${formatDayMonth(from)} to ${formatDayMonth(periodEnd)} ${parseDate(periodEnd).year}`,
            isEmpty: from > periodEnd || from > today,
            isRunning: periodEnd > today,
        };
    }

    const lastMonth = choice.anchor;
    const firstMonth = addMonths(lastMonth, 1 - monthCounts[choice.kind]);
    const from = monthStart(firstMonth);
    const periodEnd = monthEnd(lastMonth);
    const to = periodEnd < today ? periodEnd : today;
    const isMonth = choice.kind === "month";

    return {
        from,
        to,
        periodEnd,
        granularity: isMonth ? "day" : "month",
        view: isMonth ? "overview" : "trends",
        title: isMonth
            ? formatMonth(lastMonth)
            : monthSpanTitle(firstMonth, lastMonth),
        isEmpty: from > today,
        isRunning: periodEnd > today,
    };
}

/**
 * Moves a range one period back or forward: a month, six months or a year, matching the range.
 * A custom range does not move, because it has no length to step by.
 */
export function stepChoice(
    choice: RangeChoice,
    direction: -1 | 1,
): RangeChoice {
    if (choice.kind === "custom") {
        return choice;
    }

    return {
        ...choice,
        anchor: addMonths(choice.anchor, direction * monthCounts[choice.kind]),
    };
}

/**
 * Returns the same stretch of the month before a month range, for the "more than last month" notes:
 * the first days of the previous month up to the same day of the month. It is null for the other
 * kinds of range, which have no single month to compare.
 */
export function previousSpan(
    choice: RangeChoice,
    range: ReportRange,
): { from: IsoDate; to: IsoDate; label: string } | null {
    if (choice.kind !== "month" || range.isEmpty) {
        return null;
    }

    const previous = addMonths(choice.anchor, -1);
    const lastDay = Math.min(
        parseDate(range.to).day,
        parseDate(monthEnd(previous)).day,
    );
    const to = `${previous}-${pad(lastDay)}`;
    const from = monthStart(previous);

    return {
        from,
        to,
        label: `${formatDayMonth(from)} to ${formatDayMonth(to)}`,
    };
}

/** Returns true when a month bucket is still running, so it is drawn lighter and labelled "so far". */
export function isRunningMonth(bucketStart: IsoDate, today: IsoDate): boolean {
    return monthEnd(monthOf(bucketStart)) > today;
}
