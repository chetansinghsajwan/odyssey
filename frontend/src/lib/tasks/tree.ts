import type { Status, Task } from "../board/board.svelte";
import { isDone } from "./status";

/** How many direct sub-tasks of a task are done, out of how many there are. */
export type SubtaskProgress = { done: number; total: number };

/** Groups tasks by their parent, keeping their order. Top-level tasks are under the key "". */
export function childrenIndex(tasks: Task[]): Map<string, Task[]> {
    const index = new Map<string, Task[]>();

    for (const task of tasks) {
        const key = task.parentId ?? "";
        const siblings = index.get(key);

        if (siblings) {
            siblings.push(task);
        } else {
            index.set(key, [task]);
        }
    }

    return index;
}

/** Returns the IDs of every task below a task, at any depth. */
export function descendantIds(taskId: string, tasks: Task[]): Set<string> {
    const index = childrenIndex(tasks);
    const found = new Set<string>();
    const pending = [taskId];

    while (pending.length > 0) {
        const current = pending.pop() as string;

        for (const child of index.get(current) ?? []) {
            if (!found.has(child.id)) {
                found.add(child.id);
                pending.push(child.id);
            }
        }
    }

    return found;
}

/** Counts the done and the total direct sub-tasks of a task. */
export function subtaskProgress(
    taskId: string,
    tasks: Task[],
    statuses: Status[],
): SubtaskProgress {
    const subtasks = tasks.filter((task) => task.parentId === taskId);

    return {
        done: subtasks.filter((task) => isDone(task, statuses)).length,
        total: subtasks.length,
    };
}

/**
 * Returns how much of a task is finished, from 0 to 1, for a bar's fill. A task with sub-tasks
 * is the share of its sub-tasks that are done. A task without any is all or nothing.
 */
export function completionOf(
    task: Task,
    tasks: Task[],
    statuses: Status[],
): number {
    const { done, total } = subtaskProgress(task.id, tasks, statuses);

    if (total > 0) {
        return done / total;
    }

    return isDone(task, statuses) ? 1 : 0;
}
