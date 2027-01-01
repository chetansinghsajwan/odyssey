import { describe, expect, test } from "vitest";
import { sectionOf, tabSide } from "./sections.ts";

describe("sectionOf", () => {
    test("puts the board, list and gantt chart in Tasks", () => {
        expect(
            ["/tasks/board", "/tasks/list", "/tasks/gantt"].map(sectionOf),
        ).toEqual(["tasks", "tasks", "tasks"]);
    });

    test("puts every page under /finance in Finance", () => {
        expect(
            ["/finance/transactions", "/finance/charts", "/finance/manage"].map(
                sectionOf,
            ),
        ).toEqual(["finance", "finance", "finance"]);
    });

    test("names projects", () => {
        expect(sectionOf("/projects")).toBe("projects");
        expect(sectionOf("/projects/x")).toBe("other");
    });

    test("names habits", () => {
        expect(sectionOf("/habits")).toBe("habits");
    });

    test("names time", () => {
        expect(sectionOf("/time")).toBe("time");
    });

    test("names notes", () => {
        expect(sectionOf("/notes")).toBe("notes");
    });

    test("names today, the calendar and settings", () => {
        expect(sectionOf("/today")).toBe("today");
        expect(sectionOf("/calendar")).toBe("calendar");
        expect(sectionOf("/settings")).toBe("settings");
    });

    test("does not match a path that only starts with a name", () => {
        expect(sectionOf("/financex")).toBe("other");
        expect(sectionOf("/sign-in")).toBe("other");
    });
});

describe("tabSide", () => {
    test("is 1 for a tab to the right", () => {
        expect(tabSide("today", "time")).toBe(1);
    });

    test("is -1 for a tab to the left", () => {
        expect(tabSide("finance", "tasks")).toBe(-1);
    });

    test("is 0 when an area has no tab", () => {
        expect(tabSide("today", "notes")).toBe(0);
    });
});
