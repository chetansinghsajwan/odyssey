import { describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import { dragInput, snapToQuarterDay } from "./drag";
import { buildRange } from "./scale";

const range = buildRange([], new Date(2026, 11, 14));

/** Builds a task from Monday 14 Dec 09:00 for 8 working hours. */
function makeTask(overrides: Partial<Task> = {}): Task {
    return {
        id: "t1",
        title: "A task",
        description: "",
        statusId: "s1",
        priority: "none",
        startsAt: new Date(2026, 11, 14, 9).toISOString(),
        endsAt: new Date(2026, 11, 14, 17).toISOString(),
        durationHours: 8,
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

describe("snapToQuarterDay", () => {
    test("rounds to the nearest quarter", () => {
        expect(snapToQuarterDay(0.1)).toBe(0);
        expect(snapToQuarterDay(0.13)).toBe(0.25);
        expect(snapToQuarterDay(-0.6)).toBe(-0.5);
        expect(snapToQuarterDay(1.9)).toBe(2);
    });
});

describe("dragInput move", () => {
    test("moves the start by whole days and keeps the duration", () => {
        const input = dragInput(makeTask(), "move", 2.1, range);

        expect(input?.startsAt).toBe(new Date(2026, 11, 16, 9).toISOString());
        expect(input?.durationHours).toBe(8);
        expect(input?.isEndPinned).toBe(false);
        expect(input?.endsAt).toBeUndefined();
    });

    test("moves by a quarter day, which is 2 working hours", () => {
        const input = dragInput(makeTask(), "move", 0.3, range);

        expect(input?.startsAt).toBe(new Date(2026, 11, 14, 11).toISOString());
    });

    test("does nothing when the drag snaps to zero", () => {
        expect(dragInput(makeTask(), "move", 0.1, range)).toBeNull();
    });

    test("shifts the end with the start when there is no duration", () => {
        const input = dragInput(
            makeTask({ durationHours: undefined }),
            "move",
            1,
            range,
        );

        expect(input?.startsAt).toBe(new Date(2026, 11, 15, 9).toISOString());
        expect(input?.endsAt).toBe(new Date(2026, 11, 15, 17).toISOString());
    });

    test("keeps every other field of the task", () => {
        const input = dragInput(
            makeTask({ title: "Keep me", tagIds: ["x"], priority: "high" }),
            "move",
            1,
            range,
        );

        expect(input).toMatchObject({
            title: "Keep me",
            tagIds: ["x"],
            priority: "high",
        });
    });
});

describe("dragInput resize", () => {
    test("adds 8 working hours for a day", () => {
        expect(dragInput(makeTask(), "resize", 1, range)?.durationHours).toBe(
            16,
        );
    });

    test("adds 2 working hours for a quarter day and keeps the start", () => {
        const task = makeTask();
        const input = dragInput(task, "resize", 0.25, range);

        expect(input?.durationHours).toBe(10);
        expect(input?.startsAt).toBe(task.startsAt);
    });

    test("never goes below a quarter day", () => {
        expect(dragInput(makeTask(), "resize", -5, range)?.durationHours).toBe(
            2,
        );
    });

    test("works the duration out from the bar when the task has none", () => {
        const input = dragInput(
            makeTask({ durationHours: undefined }),
            "resize",
            0.5,
            range,
        );

        expect(input?.durationHours).toBe(12);
    });
});
