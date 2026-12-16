import { describe, expect, test } from "vitest";
import { makeTask, statuses } from "../calendar/fixtures";
import { groupToday } from "./today";

/** Now is Monday 14 Dec 2026, 16:00. */
const now = new Date(2026, 11, 14, 16);

/** Builds a task from a start and end on Monday 14 Dec, in local hours. */
function at(
    id: string,
    startHour: number,
    endHour: number,
    statusId = "s-todo",
) {
    return makeTask({
        id,
        statusId,
        startsAt: new Date(2026, 11, 14, startHour).toISOString(),
        endsAt: new Date(2026, 11, 14, endHour).toISOString(),
    });
}

describe("groupToday", () => {
    test("a task that ended earlier today is overdue, like in the other views", () => {
        const ended = at("ended", 9, 10);
        const { overdue, planned } = groupToday([ended], statuses, now);

        expect(overdue).toEqual([ended]);
        expect(planned).toEqual([]);
    });

    test("a task that ends later today is planned", () => {
        const later = at("later", 15, 18);
        const { overdue, planned } = groupToday([later], statuses, now);

        expect(overdue).toEqual([]);
        expect(planned).toEqual([later]);
    });

    test("an earlier day is overdue and a done task never is", () => {
        const old = makeTask({
            id: "old",
            startsAt: new Date(2026, 11, 10, 9).toISOString(),
            endsAt: new Date(2026, 11, 10, 10).toISOString(),
        });
        const done = at("done", 9, 10, "s-done");
        const { overdue, planned } = groupToday([old, done], statuses, now);

        expect(overdue).toEqual([old]);
        expect(planned).toEqual([done]);
    });

    test("planned tasks are ordered by start and tasks of other days are left out", () => {
        const late = at("late", 17, 19);
        const early = at("early", 15, 20);
        const tomorrow = makeTask({
            id: "tomorrow",
            startsAt: new Date(2026, 11, 15, 9).toISOString(),
            endsAt: new Date(2026, 11, 15, 10).toISOString(),
        });
        const { planned } = groupToday([late, tomorrow, early], statuses, now);

        expect(planned.map((task) => task.id)).toEqual(["early", "late"]);
    });
});
