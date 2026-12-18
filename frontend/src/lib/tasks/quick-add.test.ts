import { describe, expect, test } from "vitest";
import type { TaskInput } from "../board/board.svelte";
import type { Project } from "../projects/projects.svelte";
import { quickAddInput } from "./quick-add";

const projects = [
    { id: "p1", name: "Odyssey" },
    { id: "p2", name: "Helix Improved" },
] as Project[];

const context = { projects, viewerId: "me-id" };

/** Builds a task input with a title. */
function input(title: string): TaskInput {
    return { title, statusId: "s1" };
}

describe("quickAddInput", () => {
    test("picks the project and the assignee from the marks", () => {
        expect(quickAddInput(input("Fix login +odyssey @me"), context)).toEqual(
            {
                title: "Fix login",
                statusId: "s1",
                projectId: "p1",
                assigneeId: "me-id",
            },
        );
    });

    test("matches a project name with spaces by its words joined", () => {
        expect(
            quickAddInput(input("Tune +helix-improved"), context).projectId,
        ).toBe("p2");
    });

    test("keeps a mark that names nothing known", () => {
        const result = quickAddInput(input("Call +nobody @alex"), context);

        expect(result).toEqual(input("Call +nobody @alex"));
    });

    test("keeps the text when only marks were typed", () => {
        expect(quickAddInput(input("+odyssey"), context)).toEqual(
            input("+odyssey"),
        );
    });

    test("leaves an email address alone", () => {
        expect(quickAddInput(input("Mail ada@me.com"), context)).toEqual(
            input("Mail ada@me.com"),
        );
    });
});
