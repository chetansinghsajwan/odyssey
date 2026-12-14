import { describe, expect, test } from "vitest";
import type { Status, Task } from "../board/board.svelte";
import {
    defaultNewTaskStatus,
    firstStatusOf,
    isDone,
    isOverdue,
    orderedStatuses,
    statusAfterTick,
    statusTone,
} from "./status";

/** The preset statuses, deliberately out of order. */
const statuses: Status[] = [
    { id: "done", name: "Done", category: "done", position: 4 },
    { id: "review", name: "In review", category: "in_progress", position: 3 },
    { id: "doing", name: "In progress", category: "in_progress", position: 2 },
    { id: "todo", name: "To do", category: "to_do", position: 1 },
    { id: "backlog", name: "Backlog", category: "to_do", position: 0 },
];

/** Builds a task in a status. */
function makeTask(statusId: string, overrides: Partial<Task> = {}): Task {
    return {
        id: "t1",
        title: "A task",
        description: "",
        statusId,
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

describe("orderedStatuses", () => {
    test("sorts by position without changing the input", () => {
        expect(orderedStatuses(statuses).map((s) => s.id)).toEqual([
            "backlog",
            "todo",
            "doing",
            "review",
            "done",
        ]);
        expect(statuses[0].id).toBe("done");
    });
});

describe("statusTone", () => {
    test("follows the category", () => {
        expect(statusTone(statuses[0])).toBe("done");
        expect(statusTone(statuses[2])).toBe("progress");
        expect(statusTone(statuses[3])).toBe("todo");
    });

    test("gives In review its own tone", () => {
        expect(statusTone(statuses[1])).toBe("review");
    });

    test("treats a missing status as to do", () => {
        expect(statusTone(undefined)).toBe("todo");
    });
});

describe("statusAfterTick", () => {
    test("moves an open task to the first done status", () => {
        expect(statusAfterTick(makeTask("doing"), statuses)?.id).toBe("done");
    });

    test("moves a done task back to the first to-do status", () => {
        expect(statusAfterTick(makeTask("done"), statuses)?.id).toBe("backlog");
    });

    test("finds nothing when the workspace has no done status", () => {
        expect(
            statusAfterTick(makeTask("todo"), [statuses[3]]),
        ).toBeUndefined();
        expect(firstStatusOf([statuses[3]], "done")).toBeUndefined();
    });
});

describe("isOverdue", () => {
    const now = new Date("2026-12-14T12:00:00Z");

    test("flags an open task that ended in the past", () => {
        const task = makeTask("todo", { endsAt: "2026-12-10T12:00:00Z" });

        expect(isOverdue(task, statuses, now)).toBe(true);
    });

    test("does not flag a done task, a future end or a missing end", () => {
        const late = { endsAt: "2026-12-10T12:00:00Z" };

        expect(isOverdue(makeTask("done", late), statuses, now)).toBe(false);
        expect(
            isOverdue(
                makeTask("todo", { endsAt: "2026-12-20T12:00:00Z" }),
                statuses,
                now,
            ),
        ).toBe(false);
        expect(isOverdue(makeTask("todo"), statuses, now)).toBe(false);
        expect(isDone(makeTask("done"), statuses)).toBe(true);
    });
});

describe("defaultNewTaskStatus", () => {
    test("prefers the status named To do", () => {
        expect(defaultNewTaskStatus(statuses)?.id).toBe("todo");
    });

    test("falls back to the first to-do status, then to the first status", () => {
        expect(defaultNewTaskStatus([statuses[4], statuses[2]])?.id).toBe(
            "backlog",
        );
        expect(defaultNewTaskStatus([statuses[0]])?.id).toBe("done");
        expect(defaultNewTaskStatus([])).toBeUndefined();
    });
});
