import { mondayOf } from "#lib/calendar/range.ts";
import { addDays, addMonthsToDate, type IsoDate } from "#lib/finance/dates.ts";

/** Returns the date a key moves the focus to in a month grid, or null for a key that does not move it. */
export function moveFocus(date: IsoDate, key: string): IsoDate | null {
    switch (key) {
        case "ArrowLeft":
            return addDays(date, -1);
        case "ArrowRight":
            return addDays(date, 1);
        case "ArrowUp":
            return addDays(date, -7);
        case "ArrowDown":
            return addDays(date, 7);
        case "PageUp":
            return addMonthsToDate(date, -1);
        case "PageDown":
            return addMonthsToDate(date, 1);
        case "Home":
            return mondayOf(date);
        case "End":
            return addDays(mondayOf(date), 6);
        default:
            return null;
    }
}

/** Reports whether a date is inside the limits. An empty limit is no limit. */
export function isWithin(date: IsoDate, min: IsoDate, max: IsoDate): boolean {
    return (min === "" || date >= min) && (max === "" || date <= max);
}
