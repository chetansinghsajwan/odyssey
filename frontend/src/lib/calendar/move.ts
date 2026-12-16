import type { Task, TaskInput } from "../board/board.svelte";
import { type Move, movedTask, rescheduleInput } from "./reschedule";

/** The part of the board that moving a task needs. */
export type MoveBoard = {
    tasks: Task[];
    message: string | null;
    saveTask(taskId: string, input: TaskInput): Promise<Task | null>;
};

/** The moves of one task that are being saved. */
type Flight = {
    /** The moves made while a save was out, added together. They save once the save ends. */
    queued: Move | null;

    /** The task as the board shows it for the moves not confirmed yet. */
    shown: Task;

    /** The message of the whole chain, or null when its last save worked. */
    done: Promise<string | null>;
};

/** The flights of each board, by task ID. A task has at most one save out at a time. */
const flights = new WeakMap<MoveBoard, Map<string, Flight>>();

/** Puts a task in the list in place of the one with its ID. */
function replace(tasks: Task[], task: Task): Task[] {
    return tasks.map((existing) => (existing.id === task.id ? task : existing));
}

/** Returns the move that does both moves, one after the other. */
function join(first: Move, second: Move): Move {
    return {
        dayDelta: first.dayDelta + second.dayDelta,
        minuteDelta: first.minuteDelta + second.minuteDelta,
    };
}

/**
 * Moves a task on the board at once and saves the move. A task has one save out at a time: a move
 * made meanwhile shows at once and is saved after, joined with any other move made meanwhile, from
 * the task the server confirmed last, so each save carries the newest `updatedAt`. When a save
 * fails, the task goes back to the last confirmed one, the moves waiting behind it are dropped,
 * and the board's message says why. It returns that message, or null on success.
 */
export function moveTask(
    board: MoveBoard,
    task: Task,
    move: Move,
): Promise<string | null> {
    if (!rescheduleInput(task, move)) {
        return Promise.resolve(null);
    }

    const byTask = flights.get(board) ?? new Map<string, Flight>();
    const flight = byTask.get(task.id);

    flights.set(board, byTask);

    if (flight) {
        const current = board.tasks.find((other) => other.id === task.id);

        flight.queued = flight.queued ? join(flight.queued, move) : move;
        flight.shown = movedTask(current ?? task, move);
        board.tasks = replace(board.tasks, flight.shown);

        return flight.done;
    }

    const started: Flight = {
        queued: null,
        shown: task,
        done: Promise.resolve(null),
    };

    started.done = save(board, task, move, started).finally(() =>
        byTask.delete(task.id),
    );
    byTask.set(task.id, started);

    return started.done;
}

/** Saves a move and then the moves queued behind it, one at a time. */
async function save(
    board: MoveBoard,
    first: Task,
    firstMove: Move,
    flight: Flight,
): Promise<string | null> {
    let confirmed = first;
    let move: Move | null = firstMove;

    board.message = null;

    while (move) {
        const input = rescheduleInput(confirmed, move);

        if (!input || (move.dayDelta === 0 && move.minuteDelta === 0)) {
            board.tasks = replace(board.tasks, confirmed);

            return null;
        }

        flight.shown = movedTask(confirmed, move);
        board.tasks = replace(board.tasks, flight.shown);

        const saved = await board.saveTask(confirmed.id, input);

        if (!saved) {
            flight.queued = null;

            // A reload after a refusal has already put the server's task on the board.
            const current = board.tasks.find(
                (task) => task.id === confirmed.id,
            );

            if (current === flight.shown) {
                board.tasks = replace(board.tasks, confirmed);
            }

            return board.message ?? "The task could not be moved. Try again.";
        }

        confirmed = saved;
        move = flight.queued;
        flight.queued = null;
    }

    return null;
}
