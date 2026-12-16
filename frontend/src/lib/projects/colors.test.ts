import { describe, expect, test } from "vitest";
import { projectColor, projectOptions } from "./colors";
import type { Project } from "./projects.svelte";

/** Builds a project. */
function makeProject(id: string, overrides: Partial<Project> = {}): Project {
    return {
        id,
        name: `Project ${id}`,
        description: "",
        status: "active",
        colorIndex: 2,
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

describe("projectColor", () => {
    test("is the category color of the number", () => {
        expect(projectColor(4)).toBe("var(--c4)");
    });
});

describe("projectOptions", () => {
    const list = [
        makeProject("a"),
        makeProject("b", { status: "archived", colorIndex: 5 }),
    ];

    test("starts with no project, then the active projects with their colors", () => {
        expect(projectOptions(list)).toEqual([
            { value: "", label: "No project" },
            { value: "a", label: "Project a", color: 2 },
        ]);
    });

    test("keeps the archived project a record already has", () => {
        expect(projectOptions(list, { keep: "b" }).map((o) => o.label)).toEqual(
            ["No project", "Project a", "Project b (archived)"],
        );
    });

    test("lists every project for a filter, with its own first choice", () => {
        const options = projectOptions(list, { all: true, noneLabel: "Any" });

        expect(options.map((o) => o.value)).toEqual(["", "a", "b"]);
        expect(options[0]?.label).toBe("Any");
    });
});
