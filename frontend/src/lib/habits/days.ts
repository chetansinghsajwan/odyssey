import { addDays, type IsoDate } from "@odyssey/mochi/dates.ts";

/** Returns the `count` days up to and including `today`, oldest first. */
export function lastDays(count: number, today: IsoDate): IsoDate[] {
    return Array.from({ length: count }, (_, index) =>
        addDays(today, index - count + 1),
    );
}

/**
 * Counts the days in a row a habit was done, going back from today. Today not being done yet does
 * not break a streak that is alive through yesterday.
 */
export function streakOf(doneOn: IsoDate[], today: IsoDate): number {
    const done = new Set(doneOn);
    let day = done.has(today) ? today : addDays(today, -1);
    let streak = 0;

    while (done.has(day)) {
        streak++;
        day = addDays(day, -1);
    }

    return streak;
}
