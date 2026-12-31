import {
    addDays,
    addMonthsToDate,
    daysBetween,
    formatDay,
    formatMonth,
    type IsoDate,
    monthOf,
    monthStart,
    parseDate,
} from "@odyssey/mochi/dates.ts";

/** How much of the calendar one screen shows. */
export type Scale = "month" | "week" | "day";

/** The scales in the order the switch lists them, with their labels. */
export const scales: { value: Scale; label: string }[] = [
    { value: "month", label: "Month" },
    { value: "week", label: "Week" },
    { value: "day", label: "Day" },
];

/** A run of days, with both ends included. */
export type DateSpan = { from: IsoDate; to: IsoDate };

/** The month view always shows six weeks, so the grid keeps its height from month to month. */
export const monthGridDays = 42;

/** The days the timeline loads at a time. */
export const timelineWindowDays = 14;

/** The days "Show earlier" adds to the timeline. */
export const timelineEarlierDays = 7;

/** The short month names used in a week title. */
const monthNames = [
    "Jan",
    "Feb",
    "Mar",
    "Apr",
    "May",
    "Jun",
    "Jul",
    "Aug",
    "Sep",
    "Oct",
    "Nov",
    "Dec",
];

/** Returns how many days a date is after the Monday of its week: 0 for Monday, 6 for Sunday. */
export function weekdayIndex(date: IsoDate): number {
    const { year, month, day } = parseDate(date);

    return (new Date(Date.UTC(year, month - 1, day)).getUTCDay() + 6) % 7;
}

/** Returns the Monday on or before a date. The week starts on Monday: there is no setting yet. */
export function mondayOf(date: IsoDate): IsoDate {
    return addDays(date, -weekdayIndex(date));
}

/** Reports whether a date is Saturday or Sunday. */
export function isWeekend(date: IsoDate): boolean {
    return weekdayIndex(date) >= 5;
}

/** Returns the days a scale shows around a date: six weeks, one week or one day. */
export function visibleDays(scale: Scale, anchor: IsoDate): IsoDate[] {
    const first = {
        month: mondayOf(monthStart(monthOf(anchor))),
        week: mondayOf(anchor),
        day: anchor,
    }[scale];
    const count = { month: monthGridDays, week: 7, day: 1 }[scale];

    return Array.from({ length: count }, (_, index) => addDays(first, index));
}

/** Returns the first and last day a scale shows around a date. */
export function visibleSpan(scale: Scale, anchor: IsoDate): DateSpan {
    const days = visibleDays(scale, anchor);

    return { from: days[0], to: days[days.length - 1] };
}

/**
 * Returns the date a number of periods away: months, weeks or days by scale. A month step keeps
 * the day of the month, or the last day of a shorter month.
 */
export function shiftAnchor(
    scale: Scale,
    anchor: IsoDate,
    steps: number,
): IsoDate {
    if (scale === "month") {
        return addMonthsToDate(anchor, steps);
    }

    return addDays(anchor, steps * (scale === "week" ? 7 : 1));
}

/** Writes a date as `14 Dec`. */
function dayAndMonth(date: IsoDate): string {
    const { month, day } = parseDate(date);

    return `${day} ${monthNames[month - 1]}`;
}

/**
 * Returns the title of the period a scale shows: `December 2026` for a month, `14-20 Dec 2026`
 * for a week, and `Mon 14 Dec` for a day. A week across two months or two years names both.
 */
export function periodTitle(scale: Scale, anchor: IsoDate): string {
    if (scale === "month") {
        return formatMonth(monthOf(anchor));
    }

    if (scale === "day") {
        return formatDay(anchor);
    }

    const first = mondayOf(anchor);
    const last = addDays(first, 6);
    const from = parseDate(first);
    const to = parseDate(last);

    if (from.year !== to.year) {
        return `${dayAndMonth(first)} ${from.year} - ${dayAndMonth(last)} ${to.year}`;
    }

    if (from.month !== to.month) {
        return `${dayAndMonth(first)} - ${dayAndMonth(last)} ${to.year}`;
    }

    return `${from.day}-${dayAndMonth(last)} ${to.year}`;
}

/** Reports whether a date is in the same month as the anchor, for muting the days around it. */
export function isInMonthOf(date: IsoDate, anchor: IsoDate): boolean {
    return monthOf(date) === monthOf(anchor);
}

/**
 * Returns the days the timeline loads: from a number of weeks before the start to a number of
 * 14-day windows after it. "Show earlier" adds a week before and "Show more" adds a window.
 */
export function timelineSpan(
    start: IsoDate,
    earlierWeeks: number,
    windows: number,
): DateSpan {
    return {
        from: addDays(start, -earlierWeeks * timelineEarlierDays),
        to: addDays(start, windows * timelineWindowDays - 1),
    };
}

/** Lists every date of a span. */
export function datesOf(span: DateSpan): IsoDate[] {
    const count = daysBetween(span.from, span.to) + 1;

    return Array.from({ length: Math.max(0, count) }, (_, index) =>
        addDays(span.from, index),
    );
}
