import { type Task, type TaskInput, toInput } from "../board/board.svelte";
import { rescheduleInput } from "../calendar/reschedule";
import { type DayRange, dayPositionOf, workDayHours } from "./scale";

/** What dragging a bar does: move the whole task, or change its length from the right edge. */
export type DragMode = "move" | "resize";

/** A drag moves in steps of a quarter of a working day. */
export const dragStepDays = 0.25;

/** The shortest a task can be dragged to, in working hours. */
const minDurationHours = dragStepDays * workDayHours;

/** Rounds a distance in days to the nearest quarter day. */
export function snapToQuarterDay(days: number): number {
    return Math.round(days / dragStepDays) * dragStepDays;
}

/** Rounds a drag distance in days to what a drag of the mode saves: a whole day to move, a quarter to resize. */
export function snapDrag(mode: DragMode, days: number): number {
    return mode === "move" ? Math.round(days) : snapToQuarterDay(days);
}

/** Returns how many working hours a task lasts, from its duration or, failing that, its bar. */
function durationOf(task: Task, range: DayRange): number {
    if (task.durationHours !== undefined) {
        return task.durationHours;
    }

    if (!task.startsAt || !task.endsAt) {
        return minDurationHours;
    }

    const start = dayPositionOf(range, new Date(task.startsAt));
    const end = dayPositionOf(range, new Date(task.endsAt));

    return Math.max(minDurationHours, (end - start) * workDayHours);
}

/**
 * Returns the request that saves a drag of a bar by a distance in days, or null when the drag,
 * after snapping, changes nothing.
 *
 * A move shifts the start by whole days on the wall clock, so the time of day stays, and treats
 * the end like a move on the calendar does. A resize keeps the start and changes the duration by
 * the distance, at 8 working hours a day.
 */
export function dragInput(
    task: Task,
    mode: DragMode,
    deltaDays: number,
    range: DayRange,
): TaskInput | null {
    const snapped = snapDrag(mode, deltaDays);

    if (snapped === 0 || !task.startsAt) {
        return null;
    }

    const base = toInput(task);

    if (mode === "resize") {
        const current = durationOf(task, range);
        const next = Math.max(
            minDurationHours,
            current + snapped * workDayHours,
        );

        if (next === current) {
            return null;
        }

        return {
            ...base,
            durationHours: next,
            isEndPinned: false,
            endsAt: undefined,
        };
    }

    return rescheduleInput(task, { dayDelta: snapped, minuteDelta: 0 });
}
