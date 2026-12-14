import type { Task, TaskInput } from "../board/board.svelte";
import { type Move, movedTask, rescheduleInput } from "./reschedule";

/** The part of the board that moving a task needs. */
export type MoveBoard = {
    tasks: Task[];
    message: string | null;
    saveTask(taskId: string, input: TaskInput): Promise<Task | null>;
};

/** Puts a task in the list in place of the one with its ID. */
function replace(tasks: Task[], task: Task): Task[] {
    return tasks.map((existing) => (existing.id === task.id ? task : existing));
}

/**
 * Moves a task on the board at once and saves the move. When the save fails, the task goes back
 * to where it was, and the board's message says why. It returns that message, or null on success.
 */
export async function moveTask(
    board: MoveBoard,
    task: Task,
    move: Move,
): Promise<string | null> {
    const input = rescheduleInput(task, move);

    if (!input) {
        return null;
    }

    board.message = null;
    board.tasks = replace(board.tasks, movedTask(task, move));

    const saved = await board.saveTask(task.id, input);

    if (saved) {
        return null;
    }

    board.tasks = replace(board.tasks, task);

    return board.message ?? "The task could not be moved. Try again.";
}
