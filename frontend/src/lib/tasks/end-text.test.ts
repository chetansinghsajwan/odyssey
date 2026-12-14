import { describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import { draftFromTask } from "./draft";
import { editEndText } from "./end-text";

/** Builds a scheduled task ending Tuesday 15 Dec 2026 at 13:30 local time. */
function makeTask(): Task {
    return {
        id: "t1",
        title: "A task",
        description: "",
        statusId: "s1",
        priority: "none",
        startsAt: new Date(2026, 11, 14, 9, 30).toISOString(),
        endsAt: new Date(2026, 11, 15, 13, 30).toISOString(),
        durationHours: 12,
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
    };
}

describe("editEndText", () => {
    const task = makeTask();
    const saved = draftFromTask(task);

    test("shows the saved end while the schedule is untouched", () => {
        expect(editEndText(task, { ...saved }, saved)).toBe(
            "Tue 15 Dec 2026, 13:30",
        );
    });

    test("is empty once the start or the duration changes", () => {
        expect(
            editEndText(task, { ...saved, durationHours: "20" }, saved),
        ).toBe("");
        expect(
            editEndText(
                task,
                { ...saved, startsAt: "2026-12-16T09:00" },
                saved,
            ),
        ).toBe("");
    });

    test("is empty for a task with no end", () => {
        expect(
            editEndText({ ...task, endsAt: undefined }, { ...saved }, saved),
        ).toBe("");
    });
});
