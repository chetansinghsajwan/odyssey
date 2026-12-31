import { daysBetween, type IsoDate } from "@odyssey/mochi/dates.ts";
import type { Task, TaskInput } from "../board/board.svelte";
import { toInput } from "../board/board.svelte";
import { slotMinutes, snapMinute } from "./layout";
import { minuteOfDay, shiftLocal } from "./time";

/** Where a drag ends: a day, and for a drop on a time column the minute the task should start. */
export type DropTarget = { date: IsoDate; minute: number | null };

/** A change of start: whole days and then minutes, on the viewer's wall clock. */
export type Move = { dayDelta: number; minuteDelta: number };

/** The arrow keys that move a focused task chip, with Alt held. */
export type MoveKey = "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown";

/**
 * Returns the move a drop makes. The grabbed chip was on `fromDate`, and the task moves by the
 * days between that date and the target. Minutes only change for a task drawn in the time grid
 * (`isTimed`) and dropped on a time column. It returns null when nothing changes.
 */
export function moveFromDrop(
    task: Task,
    fromDate: IsoDate,
    target: DropTarget,
    isTimed: boolean,
): Move | null {
    if (!task.startsAt) {
        return null;
    }

    const dayDelta = daysBetween(fromDate, target.date);
    const minuteDelta =
        isTimed && target.minute !== null
            ? snapMinute(target.minute) - minuteOfDay(task.startsAt)
            : 0;

    if (dayDelta === 0 && minuteDelta === 0) {
        return null;
    }

    return { dayDelta, minuteDelta };
}

/**
 * Returns the move an Alt and arrow key press makes, or null for another key. Left and right
 * move a day. Up and down move a week for a chip in the month grid or the all-day strip, and half
 * an hour for a chip in the time grid.
 */
export function moveFromKey(key: string, isTimed: boolean): Move | null {
    switch (key as MoveKey) {
        case "ArrowLeft":
            return { dayDelta: -1, minuteDelta: 0 };
        case "ArrowRight":
            return { dayDelta: 1, minuteDelta: 0 };
        case "ArrowUp":
            return isTimed
                ? { dayDelta: 0, minuteDelta: -slotMinutes }
                : { dayDelta: -7, minuteDelta: 0 };
        case "ArrowDown":
            return isTimed
                ? { dayDelta: 0, minuteDelta: slotMinutes }
                : { dayDelta: 7, minuteDelta: 0 };
        default:
            return null;
    }
}

/** Returns the start and end a task has after a move. The end is only set when the task has one. */
export function movedTimes(
    task: Task,
    move: Move,
): { startsAt: string; endsAt: string | undefined } {
    if (!task.startsAt) {
        throw new Error("a task with no start cannot be moved");
    }

    return {
        startsAt: shiftLocal(task.startsAt, move.dayDelta, move.minuteDelta),
        endsAt: task.endsAt
            ? shiftLocal(task.endsAt, move.dayDelta, move.minuteDelta)
            : undefined,
    };
}

/**
 * Returns the request that saves a move, or null for a task with no start. The start moves and
 * the duration stays. A task whose end is pinned sends its end moved by the same amount. Any
 * other task leaves the end to the server, which works it out from the start and the duration.
 * A task with no duration has nothing for the server to work from, so its end moves too.
 */
export function rescheduleInput(task: Task, move: Move): TaskInput | null {
    if (!task.startsAt) {
        return null;
    }

    const times = movedTimes(task, move);
    const base = toInput(task);

    if (task.isEndPinned || task.durationHours === undefined) {
        return {
            ...base,
            startsAt: times.startsAt,
            endsAt: times.endsAt,
            isEndPinned: task.isEndPinned,
        };
    }

    return {
        ...base,
        startsAt: times.startsAt,
        endsAt: undefined,
        isEndPinned: false,
    };
}

/**
 * Returns the task as it should look at once after a move, before the server answers. The end
 * moves with the start, which is right for a pinned end and a close guess for the rest.
 */
export function movedTask(task: Task, move: Move): Task {
    const times = movedTimes(task, move);

    return { ...task, startsAt: times.startsAt, endsAt: times.endsAt };
}
