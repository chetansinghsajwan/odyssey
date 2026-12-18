import { describe, expect, test } from "vitest";
import type { Project } from "./projects.svelte";
import { descendantProjectIds, projectPath, projectRows } from "./tree";

/** Builds a project with only the fields the tree reads. */
function make(id: string, name: string, parentId?: string): Project {
    return { id, name, parentId } as Project;
}

const root = make("a", "Odyssey");
const web = make("b", "Web", "a");
const login = make("c", "Login", "b");
const other = make("d", "Dotfiles");

describe("projectRows", () => {
    test("puts each project after its parent, indented by depth", () => {
        const rows = projectRows([root, other, login, web]);

        expect(rows.map((row) => [row.project.name, row.depth])).toEqual([
            ["Odyssey", 0],
            ["Web", 1],
            ["Login", 2],
            ["Dotfiles", 0],
        ]);
    });

    test("shows a project at the top when its parent is not in the list", () => {
        expect(projectRows([login]).map((row) => row.depth)).toEqual([0]);
    });
});

describe("projectPath", () => {
    test("joins the names from the top", () => {
        const byId = new Map([root, web, login].map((p) => [p.id, p]));

        expect(projectPath(login, byId)).toBe("Odyssey / Web / Login");
        expect(projectPath(root, byId)).toBe("Odyssey");
    });
});

describe("descendantProjectIds", () => {
    test("collects the projects inside at any depth", () => {
        expect(descendantProjectIds("a", [root, web, login, other])).toEqual(
            new Set(["b", "c"]),
        );
    });
});
