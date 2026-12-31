import { type IsoDate, todayDate } from "@odyssey/mochi/dates.ts";
import { pad } from "@odyssey/mochi/pad.ts";

/** The minutes in a day. A time of day is a count of minutes after local midnight. */
export const minutesPerDay = 24 * 60;

/** Returns the calendar day a moment falls on in the viewer's time zone. */
export function localDateOf(moment: string | Date): IsoDate {
    return todayDate(typeof moment === "string" ? new Date(moment) : moment);
}

/** Returns the minutes after local midnight of a moment, in the viewer's time zone. */
export function minuteOfDay(moment: string | Date): number {
    const date = typeof moment === "string" ? new Date(moment) : moment;

    return date.getHours() * 60 + date.getMinutes();
}

/**
 * Moves a timestamp by whole days and minutes on the viewer's wall clock, and returns it as a
 * timestamp. A day later is the same time of day on the next date, also across a daylight saving
 * change, where a day is not 24 hours. Minutes then move the wall clock, so 23:45 plus 30 minutes
 * is 00:15 the next day.
 */
export function shiftLocal(
    timestamp: string,
    dayDelta: number,
    minuteDelta = 0,
): string {
    const date = new Date(timestamp);

    return new Date(
        date.getFullYear(),
        date.getMonth(),
        date.getDate() + dayDelta,
        date.getHours(),
        date.getMinutes() + minuteDelta,
        date.getSeconds(),
        date.getMilliseconds(),
    ).toISOString();
}

/** Formats minutes after midnight as a time of day, such as `9:30`. 1440 reads `24:00`. */
export function formatMinute(minute: number): string {
    const hours = Math.floor(minute / 60);
    const minutes = minute % 60;

    return `${hours}:${pad(minutes)}`;
}
