import { describe, expect, test } from "vitest";
import type { Status, Task } from "../board/board.svelte";
import { groupTasks, sortTasks } from "./grouping";

const statuses: Status[] = [
    { id: "done", name: "Done", category: "done", position: 2 },
    { id: "doing", name: "In progress", category: "in_progress", position: 1 },
    { id: "todo", name: "To do", category: "to_do", position: 0 },
];

/** Builds a task from the fields the grouping looks at. */
function makeTask(id: string, overrides: Partial<Task> = {}): Task {
    return {
        id,
        title: id,
        description: "",
        statusId: "todo",
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: `2026-12-0${id.length}T00:00:00Z`,
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

/** Builds a start timestamp from local date parts. */
function start(day: number, hour = 9): string {
    return new Date(2026, 11, day, hour).toISOString();
}

describe("sortTasks", () => {
    test("orders by priority, most urgent first", () => {
        const tasks = [
            makeTask("a", { priority: "low" }),
            makeTask("b", { priority: "urgent" }),
            makeTask("c", { priority: "none" }),
        ];

        expect(sortTasks(tasks, "priority", statuses).map((t) => t.id)).toEqual(
            ["b", "a", "c"],
        );
    });

    test("orders by start date with unscheduled tasks last", () => {
        const tasks = [
            makeTask("a"),
            makeTask("b", { startsAt: start(16) }),
            makeTask("c", { startsAt: start(14) }),
        ];

        expect(sortTasks(tasks, "start", statuses).map((t) => t.id)).toEqual([
            "c",
            "b",
            "a",
        ]);
    });

    test("orders by the column order of the status", () => {
        const tasks = [
            makeTask("a", { statusId: "done" }),
            makeTask("b", { statusId: "todo" }),
            makeTask("c", { statusId: "doing" }),
        ];

        expect(sortTasks(tasks, "status", statuses).map((t) => t.id)).toEqual([
            "b",
            "c",
            "a",
        ]);
    });
});

describe("groupTasks", () => {
    test("groups by status in column order and drops empty groups", () => {
        const tasks = [
            makeTask("a", { statusId: "done" }),
            makeTask("b", { statusId: "todo" }),
        ];
        const groups = groupTasks(tasks, "status", "start", statuses);

        expect(groups.map((g) => g.name)).toEqual(["To do", "Done"]);
        expect(groups[1].tasks.map((t) => t.id)).toEqual(["a"]);
    });

    test("groups by priority", () => {
        const tasks = [
            makeTask("a", { priority: "high" }),
            makeTask("b", { priority: "none" }),
            makeTask("c", { priority: "high" }),
        ];
        const groups = groupTasks(tasks, "priority", "start", statuses);

        expect(groups.map((g) => g.name)).toEqual(["High", "No priority"]);
        expect(groups[0].tasks).toHaveLength(2);
    });

    test("groups by start day, earliest first, and puts unscheduled last", () => {
        const tasks = [
            makeTask("a"),
            makeTask("b", { startsAt: start(16) }),
            makeTask("c", { startsAt: start(14, 9) }),
            makeTask("d", { startsAt: start(14, 15) }),
        ];
        const groups = groupTasks(tasks, "start", "priority", statuses);

        expect(groups.map((g) => g.name)).toEqual([
            "Mon 14 Dec",
            "Wed 16 Dec",
            "No start date",
        ]);
        expect(groups[0].tasks).toHaveLength(2);
    });
});
