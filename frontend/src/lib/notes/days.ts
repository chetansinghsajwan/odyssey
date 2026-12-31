import type { IsoDate } from "@odyssey/mochi/dates.ts";
import { toInputValue } from "../board/dates";
import type { Note } from "./notes.svelte";

/** The notes of one calendar day. */
export type NoteDay = { date: IsoDate; notes: Note[] };

/**
 * Groups notes by the day they are about, in the browser's time zone. The notes keep their order,
 * so a list that is newest first gives the newest day first and the newest note first in each day.
 */
export function groupByDay(notes: Note[]): NoteDay[] {
    const days: NoteDay[] = [];

    for (const note of notes) {
        const date = toInputValue(note.notedAt).slice(0, 10);
        const last = days.at(-1);

        if (last?.date === date) {
            last.notes.push(note);
        } else {
            days.push({ date, notes: [note] });
        }
    }

    return days;
}
