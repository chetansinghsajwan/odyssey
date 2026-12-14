import { describe, expect, test } from "vitest";
import {
    type CalendarRoute,
    dayRoute,
    parseRoute,
    withLayer,
    withRoute,
} from "./route";

const today = "2026-12-14";

describe("parseRoute", () => {
    test("defaults to the month calendar of today with both layers", () => {
        expect(parseRoute(new URLSearchParams(""), today)).toEqual({
            view: "calendar",
            scale: "month",
            date: today,
            layers: { tasks: true, transactions: true },
        });
    });

    test("reads each parameter", () => {
        const route = parseRoute(
            new URLSearchParams(
                "view=timeline&scale=week&date=2027-01-05&layers=tasks",
            ),
            today,
        );

        expect(route).toEqual({
            view: "timeline",
            scale: "week",
            date: "2027-01-05",
            layers: { tasks: true, transactions: false },
        });
    });

    test("reads the other layer choices", () => {
        const read = (layers: string) =>
            parseRoute(new URLSearchParams(`layers=${layers}`), today).layers;

        expect(read("transactions")).toEqual({
            tasks: false,
            transactions: true,
        });
        expect(read("none")).toEqual({ tasks: false, transactions: false });
        expect(read("junk")).toEqual({ tasks: true, transactions: true });
    });

    test("falls back for values it cannot read", () => {
        const route = parseRoute(
            new URLSearchParams("scale=year&date=2026-02-30&view=grid"),
            today,
        );

        expect(route.scale).toBe("month");
        expect(route.date).toBe(today);
        expect(route.view).toBe("calendar");
    });
});

describe("withRoute", () => {
    const base: CalendarRoute = parseRoute(new URLSearchParams(""), today);

    test("writes nothing for the defaults", () => {
        expect(withRoute(new URLSearchParams(), base, today)).toBe("");
    });

    test("writes what differs and keeps the panel parameters", () => {
        const route: CalendarRoute = {
            view: "calendar",
            scale: "day",
            date: "2026-12-20",
            layers: { tasks: false, transactions: true },
        };

        expect(
            withRoute(new URLSearchParams("task=t1&edit"), route, today),
        ).toBe("?task=t1&edit&scale=day&date=2026-12-20&layers=transactions");
    });

    test("round-trips through parseRoute", () => {
        const route: CalendarRoute = {
            view: "timeline",
            scale: "week",
            date: "2027-02-01",
            layers: { tasks: false, transactions: false },
        };
        const query = withRoute(new URLSearchParams(), route, today);

        expect(parseRoute(new URLSearchParams(query), today)).toEqual(route);
    });

    test("replaces the old calendar state", () => {
        const current = new URLSearchParams("scale=week&date=2026-12-01&x=1");

        expect(withRoute(current, base, today)).toBe("?x=1");
    });
});

describe("route helpers", () => {
    test("a day link opens the day view of the calendar", () => {
        const route = parseRoute(new URLSearchParams("view=timeline"), today);

        expect(dayRoute(route, "2026-12-18")).toMatchObject({
            view: "calendar",
            scale: "day",
            date: "2026-12-18",
        });
    });

    test("switches one layer and keeps the other", () => {
        const route = parseRoute(new URLSearchParams(""), today);

        expect(withLayer(route, "tasks", false).layers).toEqual({
            tasks: false,
            transactions: true,
        });
    });
});
