import { describe, expect, test } from "vitest";
import {
    datesOf,
    isInMonthOf,
    isWeekend,
    mondayOf,
    periodTitle,
    shiftAnchor,
    timelineSpan,
    visibleDays,
    visibleSpan,
    weekdayIndex,
} from "./range";

describe("week days", () => {
    test("counts Monday as 0 and Sunday as 6", () => {
        expect(weekdayIndex("2026-12-14")).toBe(0);
        expect(weekdayIndex("2026-12-20")).toBe(6);
        expect(mondayOf("2026-12-20")).toBe("2026-12-14");
        expect(mondayOf("2026-12-14")).toBe("2026-12-14");
    });

    test("knows the weekend", () => {
        expect(isWeekend("2026-12-19")).toBe(true);
        expect(isWeekend("2026-12-20")).toBe(true);
        expect(isWeekend("2026-12-21")).toBe(false);
    });
});

describe("visibleDays", () => {
    test("a month is six Monday-first weeks that hold the whole month", () => {
        const days = visibleDays("month", "2026-12-14");

        expect(days).toHaveLength(42);
        expect(days[0]).toBe("2026-11-30");
        expect(days[41]).toBe("2027-01-10");
        expect(days).toContain("2026-12-31");
    });

    test("a month that starts on a Monday has no days before it", () => {
        // 1 June 2026 is a Monday.
        expect(visibleDays("month", "2026-06-15")[0]).toBe("2026-06-01");
    });

    test("a month that ends on a Sunday still shows six rows", () => {
        // February 2026 starts on a Sunday and has 28 days.
        const days = visibleDays("month", "2026-02-10");

        expect(days[0]).toBe("2026-01-26");
        expect(days[41]).toBe("2026-03-08");
    });

    test("a week runs from Monday to Sunday", () => {
        expect(visibleSpan("week", "2026-12-17")).toEqual({
            from: "2026-12-14",
            to: "2026-12-20",
        });
    });

    test("a day is one day", () => {
        expect(visibleDays("day", "2026-12-17")).toEqual(["2026-12-17"]);
    });

    test("a week across the new year includes both years", () => {
        expect(visibleSpan("week", "2026-12-31")).toEqual({
            from: "2026-12-28",
            to: "2027-01-03",
        });
    });
});

describe("shiftAnchor", () => {
    test("moves by a month, a week or a day", () => {
        expect(shiftAnchor("month", "2026-12-14", 1)).toBe("2027-01-14");
        expect(shiftAnchor("week", "2026-12-14", -1)).toBe("2026-12-07");
        expect(shiftAnchor("day", "2026-12-31", 1)).toBe("2027-01-01");
    });

    test("a month step clamps to the last day of a shorter month", () => {
        expect(shiftAnchor("month", "2026-01-31", 1)).toBe("2026-02-28");
        expect(shiftAnchor("month", "2028-01-31", 1)).toBe("2028-02-29");
        expect(shiftAnchor("month", "2026-03-31", -1)).toBe("2026-02-28");
    });

    test("a step across a daylight saving change is still whole dates", () => {
        expect(shiftAnchor("week", "2026-03-25", 1)).toBe("2026-04-01");
        expect(shiftAnchor("day", "2026-10-24", 2)).toBe("2026-10-26");
    });
});

describe("periodTitle", () => {
    test("names a month in full", () => {
        expect(periodTitle("month", "2026-12-14")).toBe("December 2026");
    });

    test("names a week inside one month with its days only", () => {
        expect(periodTitle("week", "2026-12-16")).toBe("14-20 Dec 2026");
    });

    test("names a week across two months", () => {
        expect(periodTitle("week", "2026-12-02")).toBe("30 Nov - 6 Dec 2026");
    });

    test("names a week across two years", () => {
        expect(periodTitle("week", "2026-12-31")).toBe(
            "28 Dec 2026 - 3 Jan 2027",
        );
    });

    test("names a day with its weekday", () => {
        expect(periodTitle("day", "2026-12-14")).toBe("Mon 14 Dec");
    });
});

describe("timelineSpan", () => {
    test("starts at the start date and loads 14 days a window", () => {
        expect(timelineSpan("2026-12-14", 0, 1)).toEqual({
            from: "2026-12-14",
            to: "2026-12-27",
        });
        expect(timelineSpan("2026-12-14", 0, 2).to).toBe("2027-01-10");
    });

    test("goes back a week for each step of show earlier", () => {
        expect(timelineSpan("2026-12-14", 2, 1).from).toBe("2026-11-30");
    });
});

describe("helpers", () => {
    test("lists every date of a span", () => {
        expect(datesOf({ from: "2026-02-27", to: "2026-03-02" })).toEqual([
            "2026-02-27",
            "2026-02-28",
            "2026-03-01",
            "2026-03-02",
        ]);
    });

    test("knows the days of the month apart from the days around it", () => {
        expect(isInMonthOf("2026-12-31", "2026-12-14")).toBe(true);
        expect(isInMonthOf("2027-01-01", "2026-12-14")).toBe(false);
    });
});
