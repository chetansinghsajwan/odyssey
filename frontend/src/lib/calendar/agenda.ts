import {
    daysBetween,
    formatDay,
    type IsoDate,
    parseDate,
} from "@odyssey/mochi/dates.ts";
import type { Status, Task } from "../board/board.svelte";
import { orderedStatuses, type StatusTone, statusTone } from "../tasks/status";
import { type CalendarItem, itemsOnDay, type MoneyItem } from "./items";
import { type DateSpan, datesOf } from "./range";

/** One day of the agenda, with what is on it. */
export type AgendaDay = {
    date: IsoDate;

    /** `Today`, `Tomorrow` or a date such as `Mon 21 Dec`. */
    heading: string;
    isToday: boolean;
    items: CalendarItem[];

    /** The net of the day's transactions in minor units, or null when it has none. */
    netMinor: number | null;
};

/** A task with no start, as the "Not scheduled" list shows it. */
export type UnscheduledTask = {
    task: Task;
    tone: StatusTone;
    statusName: string;
};

/** Returns the heading of a day: `Today`, `Tomorrow`, `Yesterday`, or the date with its weekday. */
export function agendaHeading(date: IsoDate, today: IsoDate): string {
    const offset = daysBetween(today, date);

    if (offset === 0) {
        return "Today";
    }

    if (offset === 1) {
        return "Tomorrow";
    }

    if (offset === -1) {
        return "Yesterday";
    }

    return parseDate(date).year === parseDate(today).year
        ? formatDay(date)
        : `${formatDay(date)} ${parseDate(date).year}`;
}

/** Adds up the net of the transactions among items. Items that are due are not counted. */
function transactionNet(items: CalendarItem[]): number | null {
    const transactions = items.filter(
        (item): item is MoneyItem => item.kind === "transaction",
    );

    if (transactions.length === 0) {
        return null;
    }

    return transactions.reduce((sum, item) => sum + item.netMinor, 0);
}

/**
 * Groups items by day for the agenda, from the first day of the span to the last. A day with
 * nothing on it is skipped, except today, which is kept so the list says so.
 */
export function agendaDays(
    items: CalendarItem[],
    span: DateSpan,
    today: IsoDate,
): AgendaDay[] {
    const days: AgendaDay[] = [];

    for (const date of datesOf(span)) {
        const dayItems = itemsOnDay(items, date);

        if (dayItems.length === 0 && date !== today) {
            continue;
        }

        days.push({
            date,
            heading: agendaHeading(date, today),
            isToday: date === today,
            items: dayItems,
            netMinor: transactionNet(dayItems),
        });
    }

    return days;
}

/** Returns the tasks that have no start, in the order of their status columns and then by title. */
export function unscheduledTasks(
    tasks: Task[],
    statuses: Status[],
): UnscheduledTask[] {
    const order = new Map(
        orderedStatuses(statuses).map((status, index) => [status.id, index]),
    );

    return tasks
        .filter((task) => !task.startsAt)
        .map((task) => {
            const status = statuses.find((entry) => entry.id === task.statusId);

            return {
                task,
                tone: statusTone(status),
                statusName: status?.name ?? "",
            };
        })
        .sort(
            (a, b) =>
                (order.get(a.task.statusId) ?? 0) -
                    (order.get(b.task.statusId) ?? 0) ||
                a.task.title.localeCompare(b.task.title),
        );
}
