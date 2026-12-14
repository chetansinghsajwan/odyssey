import type { Status, Task } from "../board/board.svelte";
import { addDays, daysBetween, type IsoDate } from "../finance/dates";
import {
    type AmountTone,
    type RowLookup,
    rowView,
    ruleView,
} from "../finance/row";
import type { RecurringRule, Transaction } from "../finance/types";
import { type StatusTone, statusTone } from "../tasks/status";
import type { DateSpan } from "./range";
import { localDateOf, minuteOfDay, minutesPerDay } from "./time";

/** What a calendar item is: a task, a transaction, or a recurring transaction that is due. */
export type ItemKind = "task" | "transaction" | "due";

/**
 * A task on the calendar. It spans from `startDate` to `endDate`, both included. A task that
 * starts and ends on one day has the minutes of its start and end, and sits in the time grid. Any
 * other task, one that spans days or has no end, has no minutes and sits in the all-day strip.
 */
export type TaskItem = {
    kind: "task";
    key: string;
    task: Task;
    title: string;
    startDate: IsoDate;
    endDate: IsoDate;
    startMinute: number | null;
    endMinute: number | null;
    tone: StatusTone;
    statusName: string;
};

/** A transaction, or the next due occurrence of a recurring rule, on one day. */
export type MoneyItem = {
    kind: "transaction" | "due";
    key: string;

    /** The ID of the transaction, or of the recurring rule for a due item. */
    id: string;
    title: string;
    subtitle: string;
    date: IsoDate;
    amountMinor: number;

    /** The amount as text, with its sign, such as `-₹ 500.00`. */
    amountText: string;
    direction: AmountTone;

    /** What the item adds to the day's balance: income plus, expense minus, a transfer nothing. */
    netMinor: number;
};

/** One thing on the calendar. */
export type CalendarItem = TaskItem | MoneyItem;

/** Where a day falls in a task that spans several days. */
export type SpanPosition = "single" | "start" | "middle" | "end";

/** Returns how a transaction of a kind changes the balance, in minor units. */
function netOf(kind: Transaction["kind"], amountMinor: number): number {
    if (kind === "income") {
        return amountMinor;
    }

    return kind === "expense" ? -amountMinor : 0;
}

/**
 * Turns a task into a calendar item, or returns null when it has no start and so is not
 * scheduled. A task that ends at midnight ends on the day before.
 */
export function taskItem(task: Task, statuses: Status[]): TaskItem | null {
    if (!task.startsAt) {
        return null;
    }

    const start = new Date(task.startsAt);
    const startDate = localDateOf(start);
    const base = {
        kind: "task" as const,
        key: `task:${task.id}`,
        task,
        title: task.title,
        tone: statusTone(
            statuses.find((status) => status.id === task.statusId),
        ),
        statusName:
            statuses.find((status) => status.id === task.statusId)?.name ?? "",
    };
    const end = task.endsAt ? new Date(task.endsAt) : null;

    // A task with no end, or an end before its start, has no span to draw: it is all day.
    if (!end || end.getTime() < start.getTime()) {
        return {
            ...base,
            startDate,
            endDate: startDate,
            startMinute: null,
            endMinute: null,
        };
    }

    let endDate = localDateOf(end);
    let endMinute = minuteOfDay(end);

    if (endMinute === 0 && end.getTime() > start.getTime()) {
        endDate = addDays(endDate, -1);
        endMinute = minutesPerDay;
    }

    if (endDate === startDate) {
        return {
            ...base,
            startDate,
            endDate,
            startMinute: minuteOfDay(start),
            endMinute,
        };
    }

    return {
        ...base,
        startDate,
        endDate,
        startMinute: null,
        endMinute: null,
    };
}

/** Returns the calendar items of every scheduled task. Tasks with no start are left out. */
export function taskItems(tasks: Task[], statuses: Status[]): TaskItem[] {
    const items: TaskItem[] = [];

    for (const task of tasks) {
        const item = taskItem(task, statuses);

        if (item) {
            items.push(item);
        }
    }

    return items;
}

/** Returns the calendar items of transactions, one on the day each happened. */
export function transactionItems(
    transactions: Transaction[],
    lookup: RowLookup,
): MoneyItem[] {
    return transactions.map((tx) => {
        const view = rowView(tx, lookup);

        return {
            kind: "transaction",
            key: `tx:${tx.id}`,
            id: tx.id,
            title: view.title,
            subtitle: view.subtitle,
            date: tx.occurredOn,
            amountMinor: tx.amountMinor,
            amountText: view.amount,
            direction: view.tone,
            netMinor: netOf(tx.kind, tx.amountMinor),
        };
    });
}

/**
 * Returns the due items of recurring rules: one for each rule whose next due date is in the span.
 * Later occurrences are not worked out, so a weekly rule shows once.
 */
export function dueItems(
    rules: RecurringRule[],
    lookup: RowLookup,
    span: DateSpan,
): MoneyItem[] {
    return rules
        .filter(
            (rule) => rule.nextDueOn >= span.from && rule.nextDueOn <= span.to,
        )
        .map((rule) => {
            const view = ruleView(rule, lookup);

            return {
                kind: "due",
                key: `due:${rule.id}`,
                id: rule.id,
                title: view.title,
                subtitle: view.subtitle,
                date: rule.nextDueOn,
                amountMinor: rule.amountMinor,
                amountText: view.amount,
                direction: view.tone,
                netMinor: netOf(rule.kind, rule.amountMinor),
            };
        });
}

/** Returns the first day an item is on. */
export function itemStart(item: CalendarItem): IsoDate {
    return item.kind === "task" ? item.startDate : item.date;
}

/** Reports whether an item is on a day. A task is on every day from its start to its end. */
export function isOnDay(item: CalendarItem, date: IsoDate): boolean {
    if (item.kind === "task") {
        return item.startDate <= date && date <= item.endDate;
    }

    return item.date === date;
}

/** Returns where a day falls in a task's span: its only day, its first, a middle one or its last. */
export function spanPosition(item: TaskItem, date: IsoDate): SpanPosition {
    if (item.startDate === item.endDate) {
        return "single";
    }

    if (date === item.startDate) {
        return "start";
    }

    return date === item.endDate ? "end" : "middle";
}

/** Returns which day of a multi-day task a date is, counted from 1, and how many days it has. */
export function spanDay(
    item: TaskItem,
    date: IsoDate,
): { day: number; total: number } {
    return {
        day: daysBetween(item.startDate, date) + 1,
        total: daysBetween(item.startDate, item.endDate) + 1,
    };
}

/** Reports whether a task item sits in the time grid: it has minutes on one day. */
export function isTimed(item: CalendarItem): item is TaskItem & {
    startMinute: number;
    endMinute: number;
} {
    return item.kind === "task" && item.startMinute !== null;
}

/** The order of kinds within a day: tasks, then transactions, then what is due. */
const kindOrder: Record<ItemKind, number> = { task: 0, transaction: 1, due: 2 };

/** Orders items of one day: tasks by time first, all-day ones after, then money, due last. */
export function compareItems(a: CalendarItem, b: CalendarItem): number {
    if (a.kind !== b.kind) {
        return kindOrder[a.kind] - kindOrder[b.kind];
    }

    if (a.kind === "task" && b.kind === "task") {
        const byTime =
            (a.startMinute ?? Number.POSITIVE_INFINITY) -
            (b.startMinute ?? Number.POSITIVE_INFINITY);

        if (byTime !== 0 && !Number.isNaN(byTime)) {
            return byTime;
        }

        return a.title.localeCompare(b.title);
    }

    return a.title.localeCompare(b.title);
}

/** Returns the items on a day in display order. */
export function itemsOnDay(
    items: CalendarItem[],
    date: IsoDate,
): CalendarItem[] {
    return items.filter((item) => isOnDay(item, date)).sort(compareItems);
}
