import { todayDate } from "@odyssey/mochi/dates.ts";
import type { Status, Task } from "../board/board.svelte";
import { isOverdue } from "./status";

/** The tasks of the Today page, in the two groups it shows. */
export type TodayGroups = {
    /** Open tasks whose end has passed, as `isOverdue` counts it. */
    overdue: Task[];

    /** The other tasks that start or end today, earliest first. Done ones stay, to show progress. */
    planned: Task[];
};

/** Returns the calendar day of a timestamp in the viewer's zone, or undefined for no timestamp. */
export function dayOf(timestamp: string | undefined): string | undefined {
    return timestamp ? todayDate(new Date(timestamp)) : undefined;
}

/**
 * Splits the tasks into what is overdue and what is planned for today. Overdue is the same test
 * the other views use, which compares the end with the moment `now`, so a task that ended this
 * morning is overdue this afternoon.
 */
export function groupToday(
    tasks: Task[],
    statuses: Status[],
    now: Date,
): TodayGroups {
    const today = todayDate(now);
    const overdue = tasks.filter((task) => isOverdue(task, statuses, now));
    const planned = tasks
        .filter(
            (task) =>
                !overdue.includes(task) &&
                (dayOf(task.startsAt) === today ||
                    dayOf(task.endsAt) === today),
        )
        .sort((a, b) =>
            (a.startsAt ?? a.endsAt ?? "").localeCompare(
                b.startsAt ?? b.endsAt ?? "",
            ),
        );

    return { overdue, planned };
}
