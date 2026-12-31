import type { IsoDate } from "@odyssey/mochi/dates.ts";
import { toInputValue } from "../board/dates";
import type { TimeEntry } from "./time.svelte";

/** The entries of one calendar day, with the time they add up to. */
export type TimeDay = {
    date: IsoDate;
    entries: TimeEntry[];
    /** The seconds of the finished entries. The running timer is not counted until it stops. */
    seconds: number;
};

/**
 * Groups entries by the day they started, in the browser's time zone. The entries keep their
 * order, so a list that is newest first gives the newest day first.
 */
export function groupByDay(entries: TimeEntry[]): TimeDay[] {
    const days: TimeDay[] = [];

    for (const entry of entries) {
        const date = toInputValue(entry.startedAt).slice(0, 10);
        let day = days.at(-1);

        if (day?.date !== date) {
            day = { date, entries: [], seconds: 0 };
            days.push(day);
        }

        day.entries.push(entry);
        day.seconds += entry.durationSeconds ?? 0;
    }

    return days;
}
