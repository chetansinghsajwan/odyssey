import { describe, expect, test } from "vitest";
import { parsePanel, withPanel } from "./route";

describe("parsePanel", () => {
    test("reads each state", () => {
        expect(parsePanel(new URLSearchParams(""))).toEqual({ kind: "none" });
        expect(parsePanel(new URLSearchParams("task=t1"))).toEqual({
            kind: "view",
            taskId: "t1",
        });
        expect(parsePanel(new URLSearchParams("task=t1&edit"))).toEqual({
            kind: "edit",
            taskId: "t1",
        });
        expect(parsePanel(new URLSearchParams("new"))).toEqual({ kind: "new" });
    });

    test("lets the create dialog win over a task", () => {
        expect(parsePanel(new URLSearchParams("task=t1&new"))).toEqual({
            kind: "new",
        });
    });

    test("ignores an empty task ID", () => {
        expect(parsePanel(new URLSearchParams("task="))).toEqual({
            kind: "none",
        });
    });
});

describe("withPanel", () => {
    test("writes each state as a readable query", () => {
        const none = new URLSearchParams();

        expect(withPanel(none, { kind: "none" })).toBe("");
        expect(withPanel(none, { kind: "view", taskId: "t1" })).toBe(
            "?task=t1",
        );
        expect(withPanel(none, { kind: "edit", taskId: "t1" })).toBe(
            "?task=t1&edit",
        );
        expect(withPanel(none, { kind: "new" })).toBe("?new");
    });

    test("replaces the old state and keeps other parameters", () => {
        const current = new URLSearchParams("task=t1&edit&zoom=week");

        expect(withPanel(current, { kind: "view", taskId: "t2" })).toBe(
            "?zoom=week&task=t2",
        );
        expect(withPanel(current, { kind: "none" })).toBe("?zoom=week");
    });

    test("round-trips through parsePanel", () => {
        const query = withPanel(new URLSearchParams(), {
            kind: "edit",
            taskId: "abc",
        });

        expect(parsePanel(new URLSearchParams(query))).toEqual({
            kind: "edit",
            taskId: "abc",
        });
    });
});
