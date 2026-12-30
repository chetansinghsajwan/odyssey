import type { Priority, Status, Task } from "../board/board.svelte";
import { formatDay } from "./format";
import { orderedStatuses, statusTone, toneColor } from "./status";

/** What the list is split into groups by. */
export type GroupBy = "status" | "priority" | "start";

/** What the tasks inside a group, or an ungrouped list, are ordered by. */
export type SortBy = "status" | "priority" | "start";

/** One group of the list: a heading and the tasks under it. */
export type TaskGroup = {
    /** A stable key, used to remember whether the group is collapsed. */
    key: string;

    /** The heading. */
    name: string;

    /** The theme token for the dot beside the heading. */
    color: string;

    /** The tasks of the group, already sorted. */
    tasks: Task[];
};

/** The priorities from the most to the least urgent, which is the order groups and sorts use. */
export const priorityOrder: Priority[] = [
    "urgent",
    "high",
    "medium",
    "low",
    "none",
];

/** The heading and dot color of each priority. */
const priorityStyle: Record<Priority, { name: string; color: string }> = {
    urgent: { name: "Urgent", color: "var(--danger)" },
    high: { name: "High", color: "var(--danger)" },
    medium: { name: "Medium", color: "var(--warning)" },
    low: { name: "Low", color: "var(--text-muted)" },
    none: { name: "No priority", color: "var(--text-muted)" },
};

/** Returns the name of a priority as the list shows it. */
export function priorityName(priority: Priority): string {
    return priorityStyle[priority].name;
}

/** Returns the theme token that colors a priority. */
export function priorityColor(priority: Priority): string {
    return priorityStyle[priority].color;
}

/** Returns the start of a task as a number of milliseconds, or infinity when it has none. */
function startOf(task: Task): number {
    return task.startsAt ? new Date(task.startsAt).getTime() : Infinity;
}

/** Returns a comparison that orders tasks by a field, with the creation order as the tie. */
function comparator(
    sortBy: SortBy,
    statuses: Status[],
): (a: Task, b: Task) => number {
    const rank = new Map(
        orderedStatuses(statuses).map((status, index) => [status.id, index]),
    );

    const byField = (a: Task, b: Task): number => {
        if (sortBy === "status") {
            return (rank.get(a.statusId) ?? 0) - (rank.get(b.statusId) ?? 0);
        }

        if (sortBy === "priority") {
            return (
                priorityOrder.indexOf(a.priority) -
                priorityOrder.indexOf(b.priority)
            );
        }

        const [first, second] = [startOf(a), startOf(b)];

        return first === second ? 0 : first < second ? -1 : 1;
    };

    return (a, b) =>
        byField(a, b) || a.createdAt.localeCompare(b.createdAt) || 0;
}

/** Returns the tasks ordered by a field. The input is left as it was. */
export function sortTasks(
    tasks: Task[],
    sortBy: SortBy,
    statuses: Status[],
): Task[] {
    return [...tasks].sort(comparator(sortBy, statuses));
}

/** Returns a key for the calendar day a task starts on, in the viewer's time zone. */
function startDayKey(task: Task): string {
    if (!task.startsAt) {
        return "none";
    }

    const date = new Date(task.startsAt);

    return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`;
}

/** Splits tasks into groups by status, in the order of the board columns. */
function groupByStatus(tasks: Task[], statuses: Status[]): TaskGroup[] {
    return orderedStatuses(statuses).map((status) => ({
        key: `status:${status.id}`,
        name: status.name,
        color: toneColor(statusTone(status)),
        tasks: tasks.filter((task) => task.statusId === status.id),
    }));
}

/** Splits tasks into groups by priority, from the most to the least urgent. */
function groupByPriority(tasks: Task[]): TaskGroup[] {
    return priorityOrder.map((priority) => ({
        key: `priority:${priority}`,
        name: priorityName(priority),
        color: priorityColor(priority),
        tasks: tasks.filter((task) => task.priority === priority),
    }));
}

/** Splits tasks into groups by the day they start, earliest first, with the unscheduled last. */
function groupByStart(tasks: Task[]): TaskGroup[] {
    const groups = new Map<string, TaskGroup>();

    for (const task of tasks) {
        const key = startDayKey(task);
        const group = groups.get(key) ?? {
            key: `start:${key}`,
            name: task.startsAt ? formatDay(task.startsAt) : "No start date",
            color: "var(--text-muted)",
            tasks: [],
        };

        group.tasks.push(task);
        groups.set(key, group);
    }

    // The tasks arrive sorted by start, so the groups were made in that order already, except
    // that the unscheduled ones may have come first when the sort is by something else.
    return [...groups.values()].sort(
        (a, b) =>
            Number(a.key === "start:none") - Number(b.key === "start:none") ||
            startOf(a.tasks[0]) - startOf(b.tasks[0]) ||
            0,
    );
}

/**
 * Splits tasks into the groups the list shows. The tasks in each group are ordered by `sortBy`,
 * and groups with no tasks are left out.
 */
export function groupTasks(
    tasks: Task[],
    groupBy: GroupBy,
    sortBy: SortBy,
    statuses: Status[],
): TaskGroup[] {
    const sorted = sortTasks(tasks, sortBy, statuses);

    const groups =
        groupBy === "status"
            ? groupByStatus(sorted, statuses)
            : groupBy === "priority"
              ? groupByPriority(sorted)
              : groupByStart(sorted);

    return groups.filter((group) => group.tasks.length > 0);
}
