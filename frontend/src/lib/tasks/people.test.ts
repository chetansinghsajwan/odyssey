import { describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import { assigneeOf, initialsOf } from "./people";

/** Builds a task with an assignee. */
function makeTask(assigneeId?: string): Task {
    return {
        id: "t1",
        title: "A task",
        description: "",
        statusId: "s1",
        assigneeId,
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
    };
}

describe("initialsOf", () => {
    test("takes the first and last word", () => {
        expect(initialsOf("Chetan Singh Sajwan")).toBe("CS");
    });

    test("takes two letters of a single word", () => {
        expect(initialsOf("chetan")).toBe("CH");
    });

    test("falls back to a question mark for an empty name", () => {
        expect(initialsOf("  ")).toBe("?");
    });
});

describe("assigneeOf", () => {
    const viewer = { id: "u1", displayName: "Chetan Sajwan" };

    test("is null for an unassigned task", () => {
        expect(assigneeOf(makeTask(), viewer)).toBeNull();
    });

    test("names the viewer", () => {
        expect(assigneeOf(makeTask("u1"), viewer)).toEqual({
            initials: "CS",
            name: "Chetan Sajwan",
            isViewer: true,
        });
    });

    test("shows anyone else as unknown", () => {
        expect(assigneeOf(makeTask("u2"), viewer)?.isViewer).toBe(false);
        expect(assigneeOf(makeTask("u1"), null)?.initials).toBe("?");
    });
});
