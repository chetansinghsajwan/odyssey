import { describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import {
    draftFromTask,
    draftsEqual,
    draftToInput,
    newDraft,
    suggestedStart,
    suggestedStartOn,
    validateDraft,
} from "./draft";

/** Builds a task. */
function makeTask(overrides: Partial<Task> = {}): Task {
    return {
        id: "t1",
        title: "Write the plan",
        description: "Notes",
        statusId: "s1",
        priority: "high",
        assigneeId: "u1",
        startsAt: "2026-12-14T04:00:00.000Z",
        endsAt: "2026-12-15T08:00:00.000Z",
        durationHours: 12,
        isEndPinned: false,
        tagIds: ["tag1"],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

describe("draftFromTask and draftToInput", () => {
    test("round-trip a task without pinned end into the same duration request", () => {
        const task = makeTask();
        const input = draftToInput(draftFromTask(task), task);

        expect(input).toMatchObject({
            title: "Write the plan",
            statusId: "s1",
            priority: "high",
            assigneeId: "u1",
            startsAt: task.startsAt,
            durationHours: 12,
            isEndPinned: false,
            tagIds: ["tag1"],
        });
        expect(input.endsAt).toBeUndefined();
    });

    test("send none for an empty assignee and parent", () => {
        const draft = { ...draftFromTask(makeTask()), assigneeId: "" };
        const input = draftToInput(draft);

        expect(input.assigneeId).toBeUndefined();
        expect(input.parentId).toBeUndefined();
    });

    test("carry the project both ways and send none for an empty one", () => {
        const task = makeTask({ projectId: "p1" });
        const draft = draftFromTask(task);

        expect(draft.projectId).toBe("p1");
        expect(draftToInput(draft, task).projectId).toBe("p1");
        expect(
            draftToInput({ ...draft, projectId: "" }, task).projectId,
        ).toBeUndefined();
        expect(draftFromTask(makeTask()).projectId).toBe("");
    });

    test("keep a pinned end until the duration is edited", () => {
        const task = makeTask({ isEndPinned: true });
        const untouched = draftToInput(draftFromTask(task), task);
        const edited = draftToInput(
            { ...draftFromTask(task), durationHours: "20" },
            task,
        );

        expect(untouched).toMatchObject({
            isEndPinned: true,
            endsAt: task.endsAt,
        });
        expect(edited).toMatchObject({ isEndPinned: false, durationHours: 20 });
    });

    test("keep the existing end when the duration is cleared", () => {
        const task = makeTask();
        const input = draftToInput(
            { ...draftFromTask(task), durationHours: "" },
            task,
        );

        expect(input.endsAt).toBe(task.endsAt);
        expect(input.durationHours).toBeUndefined();
    });
});

describe("newDraft and suggestedStart", () => {
    test("a new draft with a start gets a zero hour duration", () => {
        const draft = newDraft({
            statusId: "s1",
            assigneeId: "u1",
            startsAt: "2026-12-14T09:00",
        });

        expect(draft.durationHours).toBe("0");
        expect(draft.title).toBe("");
    });

    test("suggest 09:00 today during the day and tomorrow after it", () => {
        expect(suggestedStart(new Date(2026, 11, 14, 10, 30))).toBe(
            "2026-12-14T09:00",
        );
        expect(suggestedStart(new Date(2026, 11, 14, 18, 0))).toBe(
            "2026-12-15T09:00",
        );
    });
});

describe("suggestedStartOn", () => {
    test("offers 09:00 on the given day", () => {
        expect(suggestedStartOn("2026-12-18")).toBe("2026-12-18T09:00");
    });
});

describe("validateDraft", () => {
    test("needs a title", () => {
        expect(
            validateDraft({ ...draftFromTask(makeTask()), title: " " }),
        ).toMatch(/title/);
    });

    test("rejects a duration that is not a number", () => {
        const draft = { ...draftFromTask(makeTask()), durationHours: "abc" };

        expect(validateDraft(draft)).toMatch(/duration/);
        expect(validateDraft({ ...draft, durationHours: "-1" })).toMatch(
            /duration/,
        );
    });

    test("accepts a good draft", () => {
        expect(validateDraft(draftFromTask(makeTask()))).toBeNull();
    });
});

describe("draftsEqual", () => {
    test("notices a change", () => {
        const draft = draftFromTask(makeTask());

        expect(draftsEqual(draft, { ...draft })).toBe(true);
        expect(draftsEqual(draft, { ...draft, title: "Other" })).toBe(false);
    });
});
