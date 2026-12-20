import { assert, describe, expect, test } from "vitest";
import type { Task } from "../board/board.svelte";
import { accounts, categories, makeTx } from "../finance/fixtures";
import type { RowLookup } from "../finance/row";
import type { RecurringRule } from "../finance/types";
import { makeTask, statuses } from "./fixtures";
import {
    compareItems,
    dueItems,
    isOnDay,
    isTimed,
    itemsOnDay,
    spanDay,
    spanPosition,
    taskItem,
    taskItems,
    transactionItems,
} from "./items";

const lookup: RowLookup = {
    accounts: new Map(accounts.map((account) => [account.id, account])),
    categories: new Map(categories.map((category) => [category.id, category])),
    rules: new Map(),
};

/** The calendar item of a task that has a start, as every task in these tests does. */
function itemOf(task: Task) {
    const item = taskItem(task, statuses);

    assert(item, `the task ${task.id} has no start`);

    return item;
}

function makeRule(overrides: Partial<RecurringRule> = {}): RecurringRule {
    return {
        id: "r1",
        kind: "expense",
        amountMinor: 2_000_000,
        currencyCode: "INR",
        accountId: "a1",
        categoryId: "c-rent",
        payee: "Landlord",
        note: "",
        tagIds: [],
        frequency: "monthly",
        nextDueOn: "2026-12-15",
        ...overrides,
    };
}

describe("taskItem", () => {
    test("a task that starts and ends on one day is timed", () => {
        const item = taskItem(makeTask(), statuses);

        expect(item).toMatchObject({
            startDate: "2026-12-14",
            endDate: "2026-12-14",
            startMinute: 540,
            endMinute: 600,
            tone: "todo",
            statusName: "To do",
        });
        expect(item && isTimed(item)).toBe(true);
    });

    test("a task with no start is not on the calendar", () => {
        expect(
            taskItem(makeTask({ startsAt: undefined }), statuses),
        ).toBeNull();
    });

    test("a task with no end is all day on its start", () => {
        const item = taskItem(makeTask({ endsAt: undefined }), statuses);

        expect(item).toMatchObject({
            startDate: "2026-12-14",
            endDate: "2026-12-14",
            startMinute: null,
        });
    });

    test("a task across days is all day on each of them", () => {
        const item = taskItem(
            makeTask({ endsAt: new Date(2026, 11, 16, 17).toISOString() }),
            statuses,
        );

        expect(item).toMatchObject({
            startDate: "2026-12-14",
            endDate: "2026-12-16",
            startMinute: null,
            endMinute: null,
        });
    });

    test("a task that ends at midnight ends on the day before", () => {
        const item = taskItem(
            makeTask({
                startsAt: new Date(2026, 11, 14, 20).toISOString(),
                endsAt: new Date(2026, 11, 15, 0).toISOString(),
            }),
            statuses,
        );

        expect(item).toMatchObject({
            endDate: "2026-12-14",
            startMinute: 1200,
            endMinute: 1440,
        });
    });

    test("an end before the start is treated as all day", () => {
        const item = taskItem(
            makeTask({ endsAt: new Date(2026, 11, 13, 9).toISOString() }),
            statuses,
        );

        expect(item?.startMinute).toBeNull();
        expect(item?.endDate).toBe("2026-12-14");
    });

    test("takes its tone from the status", () => {
        expect(taskItem(makeTask({ statusId: "s-done" }), statuses)?.tone).toBe(
            "done",
        );
        expect(
            taskItem(makeTask({ statusId: "s-doing" }), statuses)?.tone,
        ).toBe("progress");
    });

    test("lists only the scheduled tasks", () => {
        const items = taskItems(
            [makeTask(), makeTask({ id: "t2", startsAt: undefined })],
            statuses,
        );

        expect(items.map((item) => item.task.id)).toEqual(["t1"]);
    });
});

describe("money items", () => {
    test("shows a transaction on its day with its amount and sign", () => {
        const [item] = transactionItems(
            [makeTx({ occurredOn: "2026-12-15", categoryId: "c-food" })],
            lookup,
        );

        expect(item).toMatchObject({
            kind: "transaction",
            date: "2026-12-15",
            title: "Swiggy",
            direction: "expense",
            netMinor: -10_000,
        });
        expect(item.amountText).toBe("−₹ 100.00");
    });

    test("a transfer has no effect on the net", () => {
        const [item] = transactionItems(
            [makeTx({ kind: "transfer", toAccountId: "a2", payee: "" })],
            lookup,
        );

        expect(item.netMinor).toBe(0);
        expect(item.direction).toBe("transfer");
    });

    test("an income adds to the net", () => {
        const [item] = transactionItems(
            [makeTx({ kind: "income", amountMinor: 500_000 })],
            lookup,
        );

        expect(item.netMinor).toBe(500_000);
    });

    test("shows a rule once, on its next due day, inside the range only", () => {
        const span = { from: "2026-11-30", to: "2027-01-10" };

        expect(
            dueItems(
                [
                    makeRule(),
                    makeRule({ id: "r2", nextDueOn: "2027-02-01" }),
                    makeRule({ id: "r3", nextDueOn: "2026-11-29" }),
                ],
                lookup,
                span,
            ).map((item) => item.id),
        ).toEqual(["r1"]);
    });

    test("falls back to the category when a rule has no payee", () => {
        const [item] = dueItems([makeRule({ payee: "" })], lookup, {
            from: "2026-12-01",
            to: "2026-12-31",
        });

        expect(item).toMatchObject({ kind: "due", title: "Housing" });
    });
});

describe("days", () => {
    const item = itemOf(
        makeTask({ endsAt: new Date(2026, 11, 16, 17).toISOString() }),
    );

    test("a task is on every day of its span", () => {
        expect(isOnDay(item, "2026-12-13")).toBe(false);
        expect(isOnDay(item, "2026-12-14")).toBe(true);
        expect(isOnDay(item, "2026-12-16")).toBe(true);
        expect(isOnDay(item, "2026-12-17")).toBe(false);
    });

    test("tells where a day is in the span", () => {
        expect(spanPosition(item, "2026-12-14")).toBe("start");
        expect(spanPosition(item, "2026-12-15")).toBe("middle");
        expect(spanPosition(item, "2026-12-16")).toBe("end");
        expect(spanDay(item, "2026-12-15")).toEqual({ day: 2, total: 3 });
        expect(spanPosition(itemOf(makeTask()), "2026-12-14")).toBe("single");
    });

    test("orders a day: timed tasks, all-day tasks, transactions, due items", () => {
        const timed = itemOf(makeTask({ id: "a" }));
        const early = itemOf(
            makeTask({
                id: "b",
                startsAt: new Date(2026, 11, 14, 8).toISOString(),
                endsAt: new Date(2026, 11, 14, 8, 30).toISOString(),
            }),
        );
        const allDay = itemOf(makeTask({ id: "c", endsAt: undefined }));
        const [tx] = transactionItems(
            [makeTx({ occurredOn: "2026-12-14" })],
            lookup,
        );
        const [due] = dueItems(
            [makeRule({ nextDueOn: "2026-12-14" })],
            lookup,
            {
                from: "2026-12-14",
                to: "2026-12-14",
            },
        );

        const ordered = itemsOnDay(
            [due, tx, allDay, timed, early],
            "2026-12-14",
        );

        expect(ordered.map((entry) => entry.key)).toEqual([
            "task:b",
            "task:a",
            "task:c",
            "tx:t1",
            "due:r1",
        ]);
        expect(compareItems(timed, timed)).toBe(0);
    });
});
