/**
 * Calendar dates as plain `YYYY-MM-DD` strings, and months as `YYYY-MM`. A transaction happens on a
 * day, not at a moment, so these are never turned into a time zone aware value: the arithmetic
 * here goes through UTC only to count days, and the string that comes back is the same date in
 * every time zone.
 */

/** A calendar date as `YYYY-MM-DD`. */
export type IsoDate = string;

/** A calendar month as `YYYY-MM`. */
export type IsoMonth = string;

/** The parts of a calendar date. The month is 1 to 12. */
export type DateParts = { year: number; month: number; day: number };

/** Short weekday names, Sunday first, as `Date.getUTCDay` counts them. */
const weekdayNames = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

/** Short month names. */
const monthShortNames = [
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

/** Full month names. */
const monthLongNames = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
];

/** Pads a number to the given number of digits. */
function pad(value: number, width = 2): string {
    return String(value).padStart(width, "0");
}

/** Returns the number of days in a month, with the month as 1 to 12. */
export function daysInMonth(year: number, month: number): number {
    return new Date(Date.UTC(year, month, 0)).getUTCDate();
}

/** Returns true when the text is a real calendar date written as `YYYY-MM-DD`. */
export function isIsoDate(text: string): boolean {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text);
    if (!match) {
        return false;
    }

    const year = Number(match[1]);
    const month = Number(match[2]);
    const day = Number(match[3]);

    return (
        month >= 1 && month <= 12 && day >= 1 && day <= daysInMonth(year, month)
    );
}

/** Splits a date into its parts. It throws on text that is not a date, because that is a bug. */
export function parseDate(date: IsoDate): DateParts {
    if (!isIsoDate(date)) {
        throw new Error(`not a YYYY-MM-DD date: ${date}`);
    }

    return {
        year: Number(date.slice(0, 4)),
        month: Number(date.slice(5, 7)),
        day: Number(date.slice(8, 10)),
    };
}

/** Joins the parts of a date into `YYYY-MM-DD`. */
export function joinDate(parts: DateParts): IsoDate {
    return `${pad(parts.year, 4)}-${pad(parts.month)}-${pad(parts.day)}`;
}

/** Returns today's date in the browser's time zone, which is the day the user is living in. */
export function todayDate(now: Date = new Date()): IsoDate {
    return joinDate({
        year: now.getFullYear(),
        month: now.getMonth() + 1,
        day: now.getDate(),
    });
}

/** Returns the date a number of days after another, or before it when the count is negative. */
export function addDays(date: IsoDate, dayCount: number): IsoDate {
    const { year, month, day } = parseDate(date);
    const moved = new Date(Date.UTC(year, month - 1, day + dayCount));

    return joinDate({
        year: moved.getUTCFullYear(),
        month: moved.getUTCMonth() + 1,
        day: moved.getUTCDate(),
    });
}

/** Returns the number of days from one date to a later one. It is negative when `to` is earlier. */
export function daysBetween(from: IsoDate, to: IsoDate): number {
    const start = parseDate(from);
    const end = parseDate(to);

    return Math.round(
        (Date.UTC(end.year, end.month - 1, end.day) -
            Date.UTC(start.year, start.month - 1, start.day)) /
            86_400_000,
    );
}

/** Returns the month a date is in. */
export function monthOf(date: IsoDate): IsoMonth {
    return date.slice(0, 7);
}

/** Splits a month into its year and month number. */
function parseMonth(month: IsoMonth): { year: number; month: number } {
    const match = /^(\d{4})-(\d{2})$/.exec(month);
    const number = match ? Number(match[2]) : 0;

    if (!match || number < 1 || number > 12) {
        throw new Error(`not a YYYY-MM month: ${month}`);
    }

    return { year: Number(match[1]), month: number };
}

/** Returns the first day of a month. */
export function monthStart(month: IsoMonth): IsoDate {
    parseMonth(month);

    return `${month}-01`;
}

/** Returns the last day of a month. */
export function monthEnd(month: IsoMonth): IsoDate {
    const parts = parseMonth(month);

    return `${month}-${pad(daysInMonth(parts.year, parts.month))}`;
}

/** Returns the month a number of months after another, or before it when the count is negative. */
export function addMonths(month: IsoMonth, monthCount: number): IsoMonth {
    const parts = parseMonth(month);
    const index = parts.year * 12 + (parts.month - 1) + monthCount;

    return `${pad(Math.floor(index / 12), 4)}-${pad((index % 12) + 1)}`;
}

/** Returns every month from the first to the last, both included. */
export function monthsBetween(first: IsoMonth, last: IsoMonth): IsoMonth[] {
    const months: IsoMonth[] = [];

    for (let month = first; month <= last; month = addMonths(month, 1)) {
        months.push(month);
    }

    return months;
}

/** Returns the date one month later on the same day, or the last day of a shorter month. */
export function addMonthsToDate(date: IsoDate, monthCount: number): IsoDate {
    const { day } = parseDate(date);
    const parts = parseMonth(addMonths(monthOf(date), monthCount));

    return joinDate({
        year: parts.year,
        month: parts.month,
        day: Math.min(day, daysInMonth(parts.year, parts.month)),
    });
}

/** Returns the short weekday of a date, such as `Mon`. */
export function weekdayOf(date: IsoDate): string {
    const { year, month, day } = parseDate(date);

    return (
        weekdayNames[new Date(Date.UTC(year, month - 1, day)).getUTCDay()] ?? ""
    );
}

/** Returns the short month name of a month, such as `Dec`. */
export function monthShortName(month: IsoMonth): string {
    return monthShortNames[parseMonth(month).month - 1] ?? "";
}

/** Formats a month in full, such as `December 2026`. */
export function formatMonth(month: IsoMonth): string {
    const parts = parseMonth(month);

    return `${monthLongNames[parts.month - 1]} ${parts.year}`;
}

/** Formats a date as a short day, such as `Mon 14 Dec`. */
export function formatDay(date: IsoDate): string {
    const { month, day } = parseDate(date);

    return `${weekdayOf(date)} ${day} ${monthShortNames[month - 1]}`;
}

/** Formats a date with its year, such as `Mon 14 Dec 2026`. */
export function formatDayWithYear(date: IsoDate): string {
    return `${formatDay(date)} ${parseDate(date).year}`;
}

/** Formats a date without its weekday, such as `14 Dec`. */
export function formatDayMonth(date: IsoDate): string {
    const { month, day } = parseDate(date);

    return `${day} ${monthShortNames[month - 1]}`;
}

/** Formats the heading of a day group: `Today, Mon 14 Dec` for today and `Sun 13 Dec` otherwise. */
export function formatDayHeading(date: IsoDate, today: IsoDate): string {
    return date === today ? `Today, ${formatDay(date)}` : formatDay(date);
}

/**
 * Formats a timestamp from the API as the day and time in the browser's time zone, such as
 * `13 Dec, 9:42 pm`. It is for the "added" and "edited" notes, which are moments, not days.
 */
export function formatMoment(timestamp: string): string {
    const moment = new Date(timestamp);
    const hours = moment.getHours();
    const hour12 = hours % 12 === 0 ? 12 : hours % 12;

    return (
        `${moment.getDate()} ${monthShortNames[moment.getMonth()]}, ` +
        `${hour12}:${pad(moment.getMinutes())} ${hours < 12 ? "am" : "pm"}`
    );
}
