import { type Task, type TaskInput, toInput } from "../board/board.svelte";
import {
    type DayRange,
    dayPositionOf,
    timeAtDayPosition,
    workDayHours,
} from "./scale";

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
 * A move changes the start and keeps the duration, so the server works out the new end. A
 * resize keeps the start and changes the duration by the distance, at 8 working hours a day.
 */
export function dragInput(
    task: Task,
    mode: DragMode,
    deltaDays: number,
    range: DayRange,
): TaskInput | null {
    const snapped = snapToQuarterDay(deltaDays);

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

    const oldStart = new Date(task.startsAt);
    const newStart = timeAtDayPosition(
        range,
        dayPositionOf(range, oldStart) + snapped,
    );

    if (task.durationHours !== undefined) {
        return {
            ...base,
            startsAt: newStart.toISOString(),
            durationHours: task.durationHours,
            isEndPinned: false,
            endsAt: undefined,
        };
    }

    // Without a duration the server needs an end, so the end moves with the start.
    const shift = newStart.getTime() - oldStart.getTime();

    return {
        ...base,
        startsAt: newStart.toISOString(),
        isEndPinned: false,
        endsAt: task.endsAt
            ? new Date(new Date(task.endsAt).getTime() + shift).toISOString()
            : undefined,
    };
}
