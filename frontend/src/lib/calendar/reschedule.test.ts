import { describe, expect, test } from "vitest";
import { makeTask } from "./fixtures";
import {
    movedTask,
    moveFromDrop,
    moveFromKey,
    rescheduleInput,
} from "./reschedule";

/** A moment on the viewer's wall clock, as the API sends it. */
function at(month: number, day: number, hour: number, minute = 0): string {
    return new Date(2026, month - 1, day, hour, minute).toISOString();
}

describe("moveFromDrop", () => {
    test("moves by the days between the grabbed day and the target", () => {
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-17", minute: null },
                false,
            ),
        ).toEqual({ dayDelta: 3, minuteDelta: 0 });
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-11", minute: null },
                false,
            ),
        ).toEqual({ dayDelta: -3, minuteDelta: 0 });
    });

    test("moves a grabbed middle day of a long task by the same distance", () => {
        // The chip grabbed on the 15th and dropped on the 18th moves the task 3 days.
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-15",
                { date: "2026-12-18", minute: null },
                false,
            ),
        ).toEqual({ dayDelta: 3, minuteDelta: 0 });
    });

    test("sets the start minute for a timed task dropped on a time column", () => {
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-15", minute: 14 * 60 + 30 },
                true,
            ),
        ).toEqual({ dayDelta: 1, minuteDelta: 5 * 60 + 30 });
    });

    test("snaps the start minute to 30 minutes", () => {
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-14", minute: 9 * 60 + 50 },
                true,
            ),
        ).toEqual({ dayDelta: 0, minuteDelta: 60 });
    });

    test("ignores the minute for a chip that has no time", () => {
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-15", minute: 600 },
                false,
            ),
        ).toEqual({ dayDelta: 1, minuteDelta: 0 });
    });

    test("does nothing for a drop where the task already is", () => {
        expect(
            moveFromDrop(
                makeTask(),
                "2026-12-14",
                { date: "2026-12-14", minute: 540 },
                true,
            ),
        ).toBeNull();
        expect(
            moveFromDrop(
                makeTask({ startsAt: undefined }),
                "2026-12-14",
                { date: "2026-12-15", minute: null },
                false,
            ),
        ).toBeNull();
    });
});

describe("moveFromKey", () => {
    test("left and right move a day", () => {
        expect(moveFromKey("ArrowLeft", false)).toEqual({
            dayDelta: -1,
            minuteDelta: 0,
        });
        expect(moveFromKey("ArrowRight", true)).toEqual({
            dayDelta: 1,
            minuteDelta: 0,
        });
    });

    test("up and down move a week in the month grid", () => {
        expect(moveFromKey("ArrowUp", false)).toEqual({
            dayDelta: -7,
            minuteDelta: 0,
        });
        expect(moveFromKey("ArrowDown", false)).toEqual({
            dayDelta: 7,
            minuteDelta: 0,
        });
    });

    test("up and down move half an hour in the time grid", () => {
        expect(moveFromKey("ArrowUp", true)).toEqual({
            dayDelta: 0,
            minuteDelta: -30,
        });
        expect(moveFromKey("ArrowDown", true)).toEqual({
            dayDelta: 0,
            minuteDelta: 30,
        });
    });

    test("other keys do nothing", () => {
        expect(moveFromKey("Enter", false)).toBeNull();
    });
});

describe("rescheduleInput", () => {
    test("moves the start and leaves the end to the server", () => {
        const input = rescheduleInput(makeTask(), {
            dayDelta: 2,
            minuteDelta: 0,
        });

        expect(input).toMatchObject({
            startsAt: at(12, 16, 9),
            durationHours: 1,
            isEndPinned: false,
        });
        expect(input?.endsAt).toBeUndefined();
    });

    test("moves a pinned end by the same amount", () => {
        const input = rescheduleInput(
            makeTask({ isEndPinned: true, durationHours: 1 }),
            { dayDelta: 1, minuteDelta: 90 },
        );

        expect(input).toMatchObject({
            startsAt: at(12, 15, 10, 30),
            endsAt: at(12, 15, 11, 30),
            isEndPinned: true,
        });
    });

    test("moves the end of a task that has no duration, since the server needs one", () => {
        const input = rescheduleInput(makeTask({ durationHours: undefined }), {
            dayDelta: 1,
            minuteDelta: 0,
        });

        expect(input).toMatchObject({
            startsAt: at(12, 15, 9),
            endsAt: at(12, 15, 10),
            isEndPinned: false,
        });
    });

    test("keeps every other field", () => {
        const input = rescheduleInput(
            makeTask({
                title: "Plan",
                assigneeId: "u1",
                tagIds: ["g1"],
                priority: "high",
            }),
            { dayDelta: 1, minuteDelta: 0 },
        );

        expect(input).toMatchObject({
            title: "Plan",
            assigneeId: "u1",
            tagIds: ["g1"],
            priority: "high",
            statusId: "s-todo",
        });
    });

    test("has nothing to send for a task with no start", () => {
        expect(
            rescheduleInput(makeTask({ startsAt: undefined }), {
                dayDelta: 1,
                minuteDelta: 0,
            }),
        ).toBeNull();
    });

    test("carries a move across the end of a month", () => {
        const task = makeTask({
            startsAt: at(1, 31, 9),
            endsAt: at(1, 31, 10),
            isEndPinned: true,
        });
        const input = rescheduleInput(task, { dayDelta: 1, minuteDelta: 0 });

        expect(input?.startsAt).toBe(at(2, 1, 9));
        expect(input?.endsAt).toBe(at(2, 1, 10));
    });

    test("keeps the time of day on the days of a daylight saving change", () => {
        const task = makeTask({
            startsAt: at(3, 28, 9),
            endsAt: at(3, 28, 10),
            isEndPinned: true,
        });
        const input = rescheduleInput(task, { dayDelta: 1, minuteDelta: 0 });

        expect(input?.startsAt).toBe(at(3, 29, 9));
        expect(input?.endsAt).toBe(at(3, 29, 10));
    });
});

describe("movedTask", () => {
    test("shows the task at its new time at once", () => {
        const moved = movedTask(makeTask(), { dayDelta: 1, minuteDelta: 30 });

        expect(moved.startsAt).toBe(at(12, 15, 9, 30));
        expect(moved.endsAt).toBe(at(12, 15, 10, 30));
        expect(moved.title).toBe("Write the plan");
    });
});

describe("expectedUpdatedAt precision", () => {
    test("a move echoes the updatedAt string unchanged, microseconds included", () => {
        const task = makeTask({ updatedAt: "2026-12-01T00:00:00.123456Z" });

        expect(
            rescheduleInput(task, { dayDelta: 1, minuteDelta: 0 })
                ?.expectedUpdatedAt,
        ).toBe("2026-12-01T00:00:00.123456Z");
    });
});
