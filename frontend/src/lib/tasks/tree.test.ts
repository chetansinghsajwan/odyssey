import { describe, expect, test } from "vitest";
import type { Status, Task } from "../board/board.svelte";
import {
    childrenIndex,
    completionOf,
    descendantIds,
    subtaskProgress,
} from "./tree";

const statuses: Status[] = [
    { id: "todo", name: "To do", category: "to_do", position: 0 },
    { id: "done", name: "Done", category: "done", position: 1 },
];

/** Builds a task. */
function makeTask(id: string, statusId: string, parentId?: string): Task {
    return {
        id,
        parentId,
        title: id,
        description: "",
        statusId,
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
    };
}

const tasks = [
    makeTask("a", "todo"),
    makeTask("a1", "done", "a"),
    makeTask("a2", "todo", "a"),
    makeTask("a2x", "done", "a2"),
    makeTask("b", "done"),
    makeTask("c", "todo"),
];

describe("childrenIndex", () => {
    test("groups by parent with top-level tasks under the empty key", () => {
        const index = childrenIndex(tasks);

        expect(index.get("")?.map((t) => t.id)).toEqual(["a", "b", "c"]);
        expect(index.get("a")?.map((t) => t.id)).toEqual(["a1", "a2"]);
    });
});

describe("descendantIds", () => {
    test("finds tasks at every depth", () => {
        expect([...descendantIds("a", tasks)].sort()).toEqual([
            "a1",
            "a2",
            "a2x",
        ]);
    });

    test("is empty for a task with no sub-tasks", () => {
        expect(descendantIds("b", tasks).size).toBe(0);
    });
});

describe("subtaskProgress and completionOf", () => {
    test("count direct sub-tasks only", () => {
        expect(subtaskProgress("a", tasks, statuses)).toEqual({
            done: 1,
            total: 2,
        });
    });

    test("fill a parent by the share of done sub-tasks", () => {
        expect(completionOf(tasks[0], tasks, statuses)).toBe(0.5);
    });

    test("fill a leaf fully when done and not at all when open", () => {
        expect(completionOf(tasks[4], tasks, statuses)).toBe(1);
        expect(completionOf(tasks[5], tasks, statuses)).toBe(0);
    });
});
