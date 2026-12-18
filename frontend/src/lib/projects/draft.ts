import { type Assignee, initialsOf, type Viewer } from "../tasks/people";
import { defaultProjectColor } from "./colors";
import type { Project, ProjectInput, ProjectStatus } from "./projects.svelte";

/**
 * The fields of the project form, as the inputs hold them. An empty `startsOn`, `endsOn`,
 * `ownerId` or `parentId` means none.
 */
export type ProjectDraft = {
    name: string;
    description: string;
    status: ProjectStatus;
    startsOn: string;
    endsOn: string;
    ownerId: string;
    colorIndex: number;
    parentId: string;
};

/** Returns the form values of a project that is about to be created, owned by the viewer. */
export function newProjectDraft(ownerId: string): ProjectDraft {
    return {
        name: "",
        description: "",
        status: "active",
        startsOn: "",
        endsOn: "",
        ownerId,
        colorIndex: defaultProjectColor,
        parentId: "",
    };
}

/** Returns the form values of an existing project. */
export function draftFromProject(project: Project): ProjectDraft {
    return {
        name: project.name,
        description: project.description,
        status: project.status,
        startsOn: project.startsOn ?? "",
        endsOn: project.endsOn ?? "",
        ownerId: project.ownerId ?? "",
        colorIndex: project.colorIndex,
        parentId: project.parentId ?? "",
    };
}

/** Returns the message to show when a draft cannot be sent, or null when it can. */
export function validateProjectDraft(draft: ProjectDraft): string | null {
    if (draft.name.trim() === "") {
        return "Give the project a name.";
    }

    if (
        draft.startsOn !== "" &&
        draft.endsOn !== "" &&
        draft.endsOn < draft.startsOn
    ) {
        return "The end date cannot be before the start date.";
    }

    return null;
}

/**
 * Turns a draft into the request body. Editing carries the project's `updatedAt` as
 * `expectedUpdatedAt`, sent back as it came, so the server refuses the save when someone else
 * changed the project.
 */
export function projectDraftToInput(
    draft: ProjectDraft,
    original?: Project,
): ProjectInput {
    return {
        name: draft.name.trim(),
        description: draft.description,
        status: draft.status,
        startsOn: draft.startsOn === "" ? undefined : draft.startsOn,
        endsOn: draft.endsOn === "" ? undefined : draft.endsOn,
        ownerId: draft.ownerId === "" ? undefined : draft.ownerId,
        colorIndex: draft.colorIndex,
        parentId: draft.parentId === "" ? undefined : draft.parentId,
        expectedUpdatedAt: original?.updatedAt,
    };
}

/**
 * Returns who owns a project, ready to show as an avatar, or null when it has no owner. The API
 * has no members list yet, so an owner other than the viewer shows as a plain "?" avatar.
 */
export function ownerOf(
    project: Pick<Project, "ownerId">,
    viewer: Viewer | null,
): Assignee | null {
    if (!project.ownerId) {
        return null;
    }

    if (viewer && project.ownerId === viewer.id) {
        return {
            initials: initialsOf(viewer.displayName),
            name: viewer.displayName,
            isViewer: true,
        };
    }

    return { initials: "?", name: "Someone else", isViewer: false };
}
