import { ask } from "@odyssey/mochi/confirm/current.ts";
import type { Task } from "#lib/board/board.svelte.ts";
import { board } from "#lib/session/current.ts";

/**
 * Asks before removing a task, because its sub-tasks go with it, and then removes it. It reports
 * whether the task is gone.
 */
export async function confirmDeleteTask(task: Task): Promise<boolean> {
    const warning =
        board.subtasksOf(task.id).length > 0 ? " and its sub-tasks" : "";

    if (
        !(await ask(`Delete "${task.title}"${warning}? This cannot be undone.`))
    ) {
        return false;
    }

    return board.deleteTask(task.id);
}
