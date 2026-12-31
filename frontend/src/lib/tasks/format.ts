import { pad } from "@odyssey/mochi/pad.ts";

/** The weekday names, Sunday first, as `Date.getDay` counts them. */
const weekdays = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

/** The month names, January first. */
const months = [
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

/** Formats a timestamp as a short date in the viewer's time zone, such as "Mon 14 Dec". */
export function formatDay(timestamp: string | undefined): string {
    if (!timestamp) {
        return "";
    }

    const date = new Date(timestamp);

    return `${weekdays[date.getDay()]} ${date.getDate()} ${months[date.getMonth()]}`;
}

/** Formats a timestamp as a day and time of day, such as "Mon 14 Dec 2026, 9:30". */
export function formatDayAndTime(timestamp: string | undefined): string {
    if (!timestamp) {
        return "";
    }

    const date = new Date(timestamp);

    return (
        `${formatDay(timestamp)} ${date.getFullYear()}, ` +
        `${date.getHours()}:${pad(date.getMinutes())}`
    );
}

/** Formats a timestamp as a day and month without a weekday, such as "9 Dec". */
export function formatShortDate(timestamp: string): string {
    const date = new Date(timestamp);

    return `${date.getDate()} ${months[date.getMonth()]}`;
}

/** Formats working hours for a column, such as "12" or "1.5". A missing value is a dash. */
export function formatHours(hours: number | undefined): string {
    if (hours === undefined) {
        return "-";
    }

    return String(Math.round(hours * 100) / 100);
}

/** Returns the name of a month, three letters. */
export function monthName(monthIndex: number): string {
    return months[monthIndex];
}

/** Returns the name of a weekday, three letters, with Sunday as 0. */
export function weekdayName(weekdayIndex: number): string {
    return weekdays[weekdayIndex];
}

/** Reports whether two timestamps fall on the same calendar day in the viewer's time zone. */
export function isSameDay(a: Date, b: Date): boolean {
    return (
        a.getFullYear() === b.getFullYear() &&
        a.getMonth() === b.getMonth() &&
        a.getDate() === b.getDate()
    );
}

/** Describes when something happened for the panel footer: "today" or a short date. */
export function formatWhen(timestamp: string, now: Date): string {
    return isSameDay(new Date(timestamp), now)
        ? "today"
        : formatShortDate(timestamp);
}

/**
 * Describes how long ago something happened, such as "just now", "5 min ago", "3 h ago" or
 * "2 d ago". Anything a week old or more falls back to a short date, and a time in the future
 * counts as "just now".
 */
export function formatRelative(timestamp: string, now: Date): string {
    const minutes = Math.floor(
        (now.getTime() - new Date(timestamp).getTime()) / 60000,
    );

    if (minutes < 1) {
        return "just now";
    }

    if (minutes < 60) {
        return `${minutes} min ago`;
    }

    const hours = Math.floor(minutes / 60);
    if (hours < 24) {
        return `${hours} h ago`;
    }

    const days = Math.floor(hours / 24);
    if (days < 7) {
        return `${days} d ago`;
    }

    return formatShortDate(timestamp);
}

/** Formats a date as its full weekday, day and month, such as "Wednesday, 30 Dec". */
export function formatLongDay(date: Date): string {
    return `${date.toLocaleDateString("en-GB", { weekday: "long" })}, ${date.getDate()} ${months[date.getMonth()]}`;
}
