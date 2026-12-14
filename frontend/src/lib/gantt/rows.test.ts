import { describe, expect, test } from "vitest";
import type { Dependency, Task } from "../board/board.svelte";
import {
    barBoxOf,
    buildRows,
    linkDependencies,
    minBarWidth,
    rowHeight,
    scheduledSpans,
} from "./rows";
import { buildRange, dayWidths } from "./scale";

/** Builds a task, with local-time start and end hours on December days. */
function makeTask(
    id: string,
    schedule?: { startDay: number; endDay: number },
    parentId?: string,
): Task {
    return {
        id,
        parentId,
        title: id,
        description: "",
        statusId: "s1",
        priority: "none",
        startsAt: schedule
            ? new Date(2026, 11, schedule.startDay, 9).toISOString()
            : undefined,
        endsAt: schedule
            ? new Date(2026, 11, schedule.endDay, 17).toISOString()
            : undefined,
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
    };
}

/** Lists the ids of the task rows, with "-" for the unscheduled heading. */
function ids(rows: ReturnType<typeof buildRows>): string[] {
    return rows.map((row) => (row.kind === "task" ? row.task.id : "-"));
}

describe("buildRows", () => {
    const tasks = [
        makeTask("late", { startDay: 21, endDay: 21 }),
        makeTask("none"),
        makeTask("early", { startDay: 14, endDay: 15 }),
        makeTask("early-a", { startDay: 15, endDay: 15 }, "early"),
        makeTask("early-b", { startDay: 14, endDay: 14 }, "early"),
    ];

    test("sorts scheduled tasks by start, nests sub-tasks and puts unscheduled last", () => {
        expect(ids(buildRows(tasks, null, new Set()))).toEqual([
            "early",
            "early-b",
            "early-a",
            "late",
            "-",
            "none",
        ]);
    });

    test("hides the sub-tasks of a collapsed task", () => {
        const rows = buildRows(tasks, null, new Set(["early"]));

        expect(ids(rows)).toEqual(["early", "late", "-", "none"]);
        expect(rows[0]).toMatchObject({ hasChildren: true, isCollapsed: true });
    });

    test("limits the rows to the visible tasks", () => {
        const rows = buildRows(tasks, new Set(["late", "none"]), new Set());

        expect(ids(rows)).toEqual(["late", "-", "none"]);
    });

    test("gives a parent with no schedule the span of its sub-tasks", () => {
        const rows = buildRows(
            [
                makeTask("parent"),
                makeTask("c1", { startDay: 15, endDay: 16 }, "parent"),
                makeTask("c2", { startDay: 14, endDay: 14 }, "parent"),
            ],
            null,
            new Set(),
        );
        const parent = rows[0];

        expect(parent).toMatchObject({ isSpanDerived: true });
        expect(
            parent.kind === "task" && parent.span
                ? new Date(parent.span.start).getDate()
                : 0,
        ).toBe(14);
        expect(ids(rows)).toEqual(["parent", "c2", "c1"]);
    });

    test("omits the unscheduled heading when every task is scheduled", () => {
        expect(ids(buildRows([tasks[0]], null, new Set()))).toEqual(["late"]);
    });
});

describe("barBoxOf and linkDependencies", () => {
    const tasks = [
        makeTask("a", { startDay: 14, endDay: 14 }),
        makeTask("b", { startDay: 15, endDay: 15 }),
        makeTask("c"),
    ];
    const rows = buildRows(tasks, null, new Set());
    const range = buildRange([], new Date(2026, 11, 14));
    const dayWidth = dayWidths.day;

    test("a one-day task spans exactly one day column", () => {
        const box = barBoxOf(rows[0], 0, range, dayWidth);

        expect(box).not.toBeNull();
        expect((box?.right ?? 0) - (box?.left ?? 0)).toBe(dayWidth);
        expect(box?.centerY).toBe(rowHeight / 2);
    });

    test("gives no bar to an unscheduled row", () => {
        expect(barBoxOf(rows[2], 2, range, dayWidth)).toBeNull();
        expect(barBoxOf(rows[3], 3, range, dayWidth)).toBeNull();
    });

    test("keeps a minimum width", () => {
        const zero = buildRows(
            [makeTask("z", { startDay: 14, endDay: 14 })],
            null,
            new Set(),
        );
        const box = barBoxOf(
            {
                ...zero[0],
                span: { start: 1000, end: 1000 },
            } as (typeof zero)[0],
            0,
            buildRange([], new Date(1970, 0, 1)),
            dayWidth,
        );

        expect((box?.right ?? 0) - (box?.left ?? 0)).toBeGreaterThanOrEqual(
            minBarWidth,
        );
    });

    test("links only dependencies whose two tasks have bars", () => {
        const dependencies: Dependency[] = [
            {
                id: "d1",
                predecessorId: "a",
                successorId: "b",
                type: "finish_to_start",
                lagHours: 0,
            },
            {
                id: "d2",
                predecessorId: "a",
                successorId: "c",
                type: "finish_to_start",
                lagHours: 0,
            },
        ];
        const links = linkDependencies(rows, dependencies, range, dayWidth);

        expect(links.map((link) => link.dependency.id)).toEqual(["d1"]);
        expect(links[0].to.centerY).toBe(rowHeight + rowHeight / 2);
    });
});

describe("scheduledSpans", () => {
    test("returns one span for each task with a start and an end", () => {
        const spans = scheduledSpans([
            makeTask("a", { startDay: 14, endDay: 15 }),
            makeTask("b"),
        ]);

        expect(spans).toHaveLength(1);
        expect(spans[0].end).toBeGreaterThan(spans[0].start);
    });
});
