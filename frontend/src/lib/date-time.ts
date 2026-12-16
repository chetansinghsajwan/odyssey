import type { IsoDate } from "#lib/finance/dates.ts";
import { pad } from "#lib/pad.ts";

/** The time a day gets when someone picks a date and has not chosen a time. */
export const defaultTime = "09:00";

/** A date and a time of day, as the parts of a `datetime-local` value. */
export type DateTimeParts = { date: IsoDate; hour: string; minute: string };

/** Splits a `2026-12-15T09:30` value into its parts. A value that is not one gives empty parts. */
export function splitDateTime(value: string): DateTimeParts {
    const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}):(\d{2})/.exec(value);

    return match
        ? { date: match[1], hour: match[2], minute: match[3] }
        : { date: "", hour: "", minute: "" };
}

/** Joins the parts into a `datetime-local` value. Without a date there is no value. */
export function joinDateTime({ date, hour, minute }: DateTimeParts): string {
    if (date === "") {
        return "";
    }

    const [defaultHour, defaultMinute] = defaultTime.split(":");

    return `${date}T${hour || defaultHour}:${minute || defaultMinute}`;
}

/** Returns the two-digit numbers from 0 to one less than the count: `00`, `01` and so on. */
export function twoDigits(count: number): string[] {
    return Array.from({ length: count }, (_, index) => pad(index));
}
