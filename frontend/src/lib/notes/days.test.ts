import { describe, expect, test } from "vitest";
import { groupByDay } from "./days";
import type { Note } from "./notes.svelte";

/** Builds a note at a local time, so the test does not depend on the machine's time zone. */
function noteAt(id: string, local: string): Note {
    return {
        id,
        body: id,
        notedAt: new Date(local).toISOString(),
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
    };
}

describe("groupByDay", () => {
    test("keeps the order and starts a group when the day changes", () => {
        const days = groupByDay([
            noteAt("c", "2026-12-15T21:00"),
            noteAt("b", "2026-12-15T08:00"),
            noteAt("a", "2026-12-14T23:30"),
        ]);

        expect(
            days.map((day) => [day.date, day.notes.map((n) => n.id)]),
        ).toEqual([
            ["2026-12-15", ["c", "b"]],
            ["2026-12-14", ["a"]],
        ]);
    });

    test("gives no groups for no notes", () => {
        expect(groupByDay([])).toEqual([]);
    });
});
