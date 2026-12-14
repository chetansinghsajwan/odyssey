import { describe, expect, test } from "vitest";
import { accounts, categories, makeTx } from "../finance/fixtures";
import type { RowLookup } from "../finance/row";
import { agendaDays, agendaHeading, unscheduledTasks } from "./agenda";
import { makeTask, statuses } from "./fixtures";
import { taskItems, transactionItems } from "./items";

const lookup: RowLookup = {
    accounts: new Map(accounts.map((account) => [account.id, account])),
    categories: new Map(categories.map((category) => [category.id, category])),
    rules: new Map(),
};

const today = "2026-12-14";
const span = { from: "2026-12-14", to: "2026-12-27" };

describe("agendaHeading", () => {
    test("names today, tomorrow and yesterday", () => {
        expect(agendaHeading("2026-12-14", today)).toBe("Today");
        expect(agendaHeading("2026-12-15", today)).toBe("Tomorrow");
        expect(agendaHeading("2026-12-13", today)).toBe("Yesterday");
    });

    test("writes other days with the weekday, and the year when it differs", () => {
        expect(agendaHeading("2026-12-21", today)).toBe("Mon 21 Dec");
        expect(agendaHeading("2027-01-04", today)).toBe("Mon 4 Jan 2027");
    });
});

describe("agendaDays", () => {
    test("groups by day and skips empty days except today", () => {
        const items = [
            ...taskItems(
                [
                    makeTask({
                        startsAt: new Date(2026, 11, 16, 9).toISOString(),
                        endsAt: new Date(2026, 11, 16, 10).toISOString(),
                    }),
                ],
                statuses,
            ),
            ...transactionItems([makeTx({ occurredOn: "2026-12-18" })], lookup),
        ];
        const days = agendaDays(items, span, today);

        expect(days.map((day) => day.date)).toEqual([
            "2026-12-14",
            "2026-12-16",
            "2026-12-18",
        ]);
        expect(days[0]).toMatchObject({ heading: "Today", isToday: true });
        expect(days[0].items).toHaveLength(0);
    });

    test("totals the net of the day's transactions", () => {
        const items = transactionItems(
            [
                makeTx({
                    id: "a",
                    occurredOn: "2026-12-16",
                    amountMinor: 10_000,
                }),
                makeTx({
                    id: "b",
                    occurredOn: "2026-12-16",
                    kind: "income",
                    amountMinor: 50_000,
                }),
                makeTx({
                    id: "c",
                    occurredOn: "2026-12-16",
                    kind: "transfer",
                    toAccountId: "a2",
                }),
            ],
            lookup,
        );
        const day = agendaDays(items, span, today).find(
            (entry) => entry.date === "2026-12-16",
        );

        expect(day?.netMinor).toBe(40_000);
    });

    test("has no total for a day of tasks only", () => {
        const items = taskItems([makeTask()], statuses);
        const day = agendaDays(items, span, today)[0];

        expect(day.items).toHaveLength(1);
        expect(day.netMinor).toBeNull();
    });

    test("lists a task that spans days on each of them", () => {
        const items = taskItems(
            [makeTask({ endsAt: new Date(2026, 11, 16, 17).toISOString() })],
            statuses,
        );

        expect(agendaDays(items, span, today).map((day) => day.date)).toEqual([
            "2026-12-14",
            "2026-12-15",
            "2026-12-16",
        ]);
    });

    test("keeps today when it is the only day with nothing", () => {
        expect(agendaDays([], span, today)).toHaveLength(1);
    });

    test("leaves today out when it is not in the span", () => {
        expect(
            agendaDays([], { from: "2026-12-20", to: "2026-12-27" }, today),
        ).toEqual([]);
    });
});

describe("unscheduledTasks", () => {
    test("lists tasks with no start by status order, then title", () => {
        const list = unscheduledTasks(
            [
                makeTask({
                    id: "a",
                    title: "Zed",
                    startsAt: undefined,
                    statusId: "s-todo",
                }),
                makeTask({
                    id: "b",
                    title: "Done one",
                    startsAt: undefined,
                    statusId: "s-done",
                }),
                makeTask({
                    id: "c",
                    title: "Alpha",
                    startsAt: undefined,
                    statusId: "s-todo",
                }),
                makeTask({ id: "d" }),
            ],
            statuses,
        );

        expect(list.map((entry) => entry.task.id)).toEqual(["c", "a", "b"]);
        expect(list[2]).toMatchObject({ tone: "done", statusName: "Done" });
    });
});
