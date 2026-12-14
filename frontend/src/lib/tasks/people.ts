import type { Task } from "../board/board.svelte";

/** The signed-in user, as far as the task views need to know them. */
export type Viewer = { id: string; displayName: string };

/** Who a task is assigned to, ready to show as an avatar. */
export type Assignee = {
    /** The one or two letters in the avatar. */
    initials: string;

    /** The name to show beside it. */
    name: string;

    /** True when the assignee is the signed-in user. */
    isViewer: boolean;
};

/** Returns the first letters of the first and last word of a name, in capitals. */
export function initialsOf(displayName: string): string {
    const words = displayName.trim().split(/\s+/).filter(Boolean);

    if (words.length === 0) {
        return "?";
    }

    if (words.length === 1) {
        return words[0].slice(0, 2).toUpperCase();
    }

    return (words[0][0] + words[words.length - 1][0]).toUpperCase();
}

/**
 * Returns who a task is assigned to, or null when it is unassigned. The API has no members
 * list yet, so an assignee other than the viewer is shown as a plain "?" avatar.
 */
export function assigneeOf(task: Task, viewer: Viewer | null): Assignee | null {
    if (!task.assigneeId) {
        return null;
    }

    if (viewer && task.assigneeId === viewer.id) {
        return {
            initials: initialsOf(viewer.displayName),
            name: viewer.displayName,
            isViewer: true,
        };
    }

    return { initials: "?", name: "Someone else", isViewer: false };
}
