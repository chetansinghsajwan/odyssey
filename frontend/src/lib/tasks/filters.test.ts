import { describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import {
    activeFilterCount,
    emptyFilter,
    matchesFilter,
    matchingWithAncestors,
} from "./filters";

const context = {
    viewerId: "me",
    tags: [
        { id: "tag-work", name: "work" },
        { id: "tag-life", name: "life" },
    ],
};

/** Builds a task. */
function makeTask(id: string, overrides: Partial<Task> = {}): Task {
    return {
        id,
        title: `Task ${id}`,
        description: "",
        statusId: "s1",
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

describe("matchesFilter", () => {
    test("lets everything through when empty", () => {
        expect(matchesFilter(makeTask("a"), emptyFilter(), context)).toBe(true);
    });

    test("keeps only the viewer's tasks for assignee Me", () => {
        const filter = { ...emptyFilter(), assigneeMe: true };

        expect(
            matchesFilter(makeTask("a", { assigneeId: "me" }), filter, context),
        ).toBe(true);
        expect(
            matchesFilter(makeTask("a", { assigneeId: "x" }), filter, context),
        ).toBe(false);
        expect(matchesFilter(makeTask("a"), filter, context)).toBe(false);
    });

    test("filters by priority, status and tag", () => {
        const task = makeTask("a", {
            priority: "high",
            statusId: "s2",
            tagIds: ["tag-work"],
        });

        expect(
            matchesFilter(
                task,
                { ...emptyFilter(), priority: "high" },
                context,
            ),
        ).toBe(true);
        expect(
            matchesFilter(task, { ...emptyFilter(), priority: "low" }, context),
        ).toBe(false);
        expect(
            matchesFilter(task, { ...emptyFilter(), statusId: "s1" }, context),
        ).toBe(false);
        expect(
            matchesFilter(
                task,
                { ...emptyFilter(), tagId: "tag-work" },
                context,
            ),
        ).toBe(true);
        expect(
            matchesFilter(
                task,
                { ...emptyFilter(), tagId: "tag-life" },
                context,
            ),
        ).toBe(false);
    });

    test("filters by project", () => {
        const filter = { ...emptyFilter(), projectId: "p1" };

        expect(
            matchesFilter(makeTask("a", { projectId: "p1" }), filter, context),
        ).toBe(true);
        expect(
            matchesFilter(makeTask("a", { projectId: "p2" }), filter, context),
        ).toBe(false);
        expect(matchesFilter(makeTask("a"), filter, context)).toBe(false);
        expect(matchesFilter(makeTask("a"), emptyFilter(), context)).toBe(true);
    });

    test("searches the title, description and tag names without case", () => {
        const task = makeTask("a", {
            title: "Write the Q4 report",
            description: "For finance",
            tagIds: ["tag-work"],
        });
        const search = (text: string) =>
            matchesFilter(task, { ...emptyFilter(), search: text }, context);

        expect(search("q4")).toBe(true);
        expect(search("FINANCE")).toBe(true);
        expect(search("work")).toBe(true);
        expect(search("holiday")).toBe(false);
    });
});

describe("matchingWithAncestors", () => {
    test("keeps the parents of a matching sub-task", () => {
        const tasks = [
            makeTask("p"),
            makeTask("c", { parentId: "p", assigneeId: "me" }),
            makeTask("other"),
        ];
        const filter = { ...emptyFilter(), assigneeMe: true };

        expect(
            [...matchingWithAncestors(tasks, filter, context)].sort(),
        ).toEqual(["c", "p"]);
    });
});

describe("activeFilterCount", () => {
    test("counts the switched-on parts", () => {
        expect(activeFilterCount(emptyFilter())).toBe(0);
        expect(
            activeFilterCount({
                ...emptyFilter(),
                assigneeMe: true,
                search: " x ",
            }),
        ).toBe(2);
        expect(activeFilterCount({ ...emptyFilter(), projectId: "p1" })).toBe(
            1,
        );
    });
});
