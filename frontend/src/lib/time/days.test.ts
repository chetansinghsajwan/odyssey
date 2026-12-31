import { expect, test } from "vitest";
import { groupByDay } from "./days";
import type { TimeEntry } from "./time.svelte";

/** Builds an entry for the tests. */
function makeEntry(overrides: Partial<TimeEntry> = {}): TimeEntry {
    return {
        id: "e1",
        description: "",
        startedAt: "2026-12-14T09:00:00",
        durationSeconds: 600,
        isRunning: false,
        pausedSeconds: 0,
        createdAt: "2026-12-14T09:00:00Z",
        updatedAt: "2026-12-14T09:00:00Z",
        ...overrides,
    };
}

test("groups the entries by day and adds up the finished time", () => {
    const days = groupByDay([
        makeEntry({ id: "a", startedAt: "2026-12-15T10:00:00" }),
        makeEntry({ id: "b", startedAt: "2026-12-14T15:00:00" }),
        makeEntry({
            id: "c",
            startedAt: "2026-12-14T09:00:00",
            durationSeconds: 300,
        }),
    ]);

    expect(days.map((day) => [day.date, day.seconds])).toEqual([
        ["2026-12-15", 600],
        ["2026-12-14", 900],
    ]);
    expect(days[1]?.entries.map((entry) => entry.id)).toEqual(["b", "c"]);
});

test("does not count a running timer", () => {
    const days = groupByDay([
        makeEntry({ durationSeconds: undefined, isRunning: true }),
    ]);

    expect(days[0]?.seconds).toBe(0);
});
