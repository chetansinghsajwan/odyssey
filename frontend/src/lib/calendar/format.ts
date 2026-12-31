import { formatDay, type IsoDate } from "@odyssey/mochi/dates.ts";
import { formatMoney } from "../finance/money";
import {
    type CalendarItem,
    spanDay,
    spanPosition,
    type TaskItem,
} from "./items";
import { formatMinute } from "./time";

/** Returns the time span of a task on a day, such as `9:00-11:30`, or an empty text when all day. */
export function formatTaskTime(item: TaskItem): string {
    if (item.startMinute === null || item.endMinute === null) {
        return "";
    }

    return `${formatMinute(item.startMinute)}-${formatMinute(item.endMinute)}`;
}

/** Returns where a day is in a task that spans several days, such as `Day 2 of 3`, or empty. */
export function formatSpanDay(item: TaskItem, date: IsoDate): string {
    if (spanPosition(item, date) === "single") {
        return "";
    }

    const { day, total } = spanDay(item, date);

    return `Day ${day} of ${total}`;
}

/** Returns the net of a day's transactions with a sign, such as `+₹ 500.00` or `−₹ 1,240.00`. */
export function formatNet(netMinor: number): string {
    return formatMoney(netMinor, { sign: "always" });
}

/** Describes an item for a screen reader or a tooltip, with its day. */
export function describeItem(item: CalendarItem, date: IsoDate): string {
    if (item.kind === "task") {
        const time = formatTaskTime(item);
        const span = formatSpanDay(item, date);

        return [item.title, item.statusName, time, span]
            .filter(Boolean)
            .join(", ");
    }

    const prefix = item.kind === "due" ? "Due: " : "";

    return `${prefix}${item.title}, ${item.amountText}, ${formatDay(date)}`;
}
