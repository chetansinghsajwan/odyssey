import { describe, expect, test } from "vitest";
import {
    draftFromProject,
    newProjectDraft,
    ownerOf,
    projectDraftToInput,
    validateProjectDraft,
} from "./draft";
import type { Project } from "./projects.svelte";

/** Builds a project. */
function makeProject(overrides: Partial<Project> = {}): Project {
    return {
        id: "p1",
        name: "Website",
        description: "Redo it",
        status: "active",
        startsOn: "2026-12-14",
        endsOn: "2027-01-20",
        ownerId: "u1",
        colorIndex: 3,
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T08:30:15.123456Z",
        ...overrides,
    };
}

describe("project drafts", () => {
    test("a new draft is active, owned by the viewer, with the first color", () => {
        expect(newProjectDraft("u1")).toMatchObject({
            name: "",
            status: "active",
            ownerId: "u1",
            colorIndex: 1,
        });
    });

    test("round-trip a project, sending its updatedAt back unchanged", () => {
        const project = makeProject();

        expect(projectDraftToInput(draftFromProject(project), project)).toEqual(
            {
                name: "Website",
                description: "Redo it",
                status: "active",
                startsOn: "2026-12-14",
                endsOn: "2027-01-20",
                ownerId: "u1",
                colorIndex: 3,
                expectedUpdatedAt: "2026-12-14T08:30:15.123456Z",
            },
        );
    });

    test("send none for empty dates and owner, and trim the name", () => {
        const input = projectDraftToInput({
            ...newProjectDraft(""),
            name: "  App ",
        });

        expect(input).toMatchObject({ name: "App" });
        expect(input.startsOn).toBeUndefined();
        expect(input.endsOn).toBeUndefined();
        expect(input.ownerId).toBeUndefined();
        expect(input.expectedUpdatedAt).toBeUndefined();
    });
});

describe("validateProjectDraft", () => {
    test("needs a name", () => {
        expect(validateProjectDraft(newProjectDraft("u1"))).toMatch(/name/);
    });

    test("refuses an end before the start", () => {
        const draft = {
            ...draftFromProject(makeProject()),
            endsOn: "2026-12-01",
        };

        expect(validateProjectDraft(draft)).toMatch(/end date/);
    });

    test("accepts a good draft and a project with one date only", () => {
        expect(
            validateProjectDraft(draftFromProject(makeProject())),
        ).toBeNull();
        expect(
            validateProjectDraft({
                ...draftFromProject(makeProject()),
                startsOn: "",
            }),
        ).toBeNull();
    });
});

describe("ownerOf", () => {
    const viewer = { id: "u1", displayName: "Chetan Singh" };

    test("is nobody for a project without an owner", () => {
        expect(ownerOf(makeProject({ ownerId: undefined }), viewer)).toBeNull();
    });

    test("is the viewer, or someone else", () => {
        expect(ownerOf(makeProject(), viewer)).toMatchObject({
            initials: "CS",
            isViewer: true,
        });
        expect(ownerOf(makeProject({ ownerId: "u2" }), viewer)).toMatchObject({
            name: "Someone else",
            isViewer: false,
        });
    });
});
