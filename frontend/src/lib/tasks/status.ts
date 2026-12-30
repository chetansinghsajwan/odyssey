import type { Status, StatusCategory, Task } from "../board/board.svelte";

/**
 * How a status looks on a bar, a dot or a badge. It follows the status category, except that a
 * status named "In review" gets its own tone so work waiting for a check stands out.
 */
export type StatusTone = "todo" | "progress" | "review" | "done";

/** The name of the status that gets the review tone. It is a preset of every new workspace. */
const reviewStatusName = "in review";

/** The CSS color of each tone, as theme tokens. */
const toneColors: Record<StatusTone, string> = {
    todo: "var(--text-muted)",
    progress: "var(--accent)",
    review: "var(--warning)",
    done: "var(--success)",
};

/** Returns the statuses in the order of the board columns, lowest position first. */
export function orderedStatuses(statuses: Status[]): Status[] {
    return [...statuses].sort((a, b) => a.position - b.position);
}

/** Returns the tone of a status. */
export function statusTone(status: Status | undefined): StatusTone {
    if (!status) {
        return "todo";
    }

    if (status.name.trim().toLowerCase() === reviewStatusName) {
        return "review";
    }

    if (status.category === "done") {
        return "done";
    }

    return status.category === "in_progress" ? "progress" : "todo";
}

/** Returns the theme token that colors a tone. */
export function toneColor(tone: StatusTone): string {
    return toneColors[tone];
}

/** Returns the first status of a category in column order, or undefined when it has none. */
export function firstStatusOf(
    statuses: Status[],
    category: StatusCategory,
): Status | undefined {
    return orderedStatuses(statuses).find(
        (status) => status.category === category,
    );
}

/** Reports whether a task is in a status of the done category. */
export function isDone(task: Task, statuses: Status[]): boolean {
    return (
        statuses.find((status) => status.id === task.statusId)?.category ===
        "done"
    );
}

/**
 * Returns the status a task moves to when its checkbox is ticked: the first done status, or the
 * first to-do status when the task is already done. It is undefined when the workspace has no
 * such status.
 */
export function statusAfterTick(
    task: Task,
    statuses: Status[],
): Status | undefined {
    return firstStatusOf(statuses, isDone(task, statuses) ? "to_do" : "done");
}

/** Reports whether a task is overdue: its end is in the past and it is not done. */
export function isOverdue(task: Task, statuses: Status[], now: Date): boolean {
    if (!task.endsAt || isDone(task, statuses)) {
        return false;
    }

    return new Date(task.endsAt).getTime() < now.getTime();
}

/** The name of the status a new task starts in, when the workspace has one with that name. */
const newTaskStatusName = "to do";

/**
 * Returns the status the create dialog starts with: the one named "To do", else the first
 * to-do status, else the first status. It is undefined only when there are no statuses.
 */
export function defaultNewTaskStatus(statuses: Status[]): Status | undefined {
    return (
        statuses.find(
            (status) => status.name.trim().toLowerCase() === newTaskStatusName,
        ) ??
        firstStatusOf(statuses, "to_do") ??
        orderedStatuses(statuses)[0]
    );
}
