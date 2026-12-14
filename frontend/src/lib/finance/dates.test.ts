import { describe, expect, test } from "vitest";
import {
    addDays,
    addMonths,
    addMonthsToDate,
    daysBetween,
    daysInMonth,
    formatDay,
    formatDayHeading,
    formatDayWithYear,
    formatMonth,
    isIsoDate,
    monthEnd,
    monthOf,
    monthStart,
    monthsBetween,
    parseDate,
    todayDate,
    weekdayOf,
} from "./dates";

describe("dates as plain strings", () => {
    test("checks that a date is real", () => {
        expect(isIsoDate("2026-12-14")).toBe(true);
        expect(isIsoDate("2024-02-29")).toBe(true);
        expect(isIsoDate("2026-02-29")).toBe(false);
        expect(isIsoDate("2026-13-01")).toBe(false);
        expect(isIsoDate("2026-1-1")).toBe(false);
        expect(isIsoDate("")).toBe(false);
    });

    test("refuses to split text that is not a date", () => {
        expect(() => parseDate("tomorrow")).toThrow();
        expect(parseDate("2026-12-14")).toEqual({
            year: 2026,
            month: 12,
            day: 14,
        });
    });

    test("takes today from the local calendar, not from UTC", () => {
        expect(todayDate(new Date(2026, 11, 14, 23, 59))).toBe("2026-12-14");
        expect(todayDate(new Date(2026, 0, 1, 0, 1))).toBe("2026-01-01");
    });

    test("adds days across month and year ends", () => {
        expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
        expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
        expect(addDays("2024-02-28", 1)).toBe("2024-02-29");
        expect(daysBetween("2026-12-01", "2026-12-14")).toBe(13);
        expect(daysBetween("2026-12-14", "2026-12-01")).toBe(-13);
    });

    test("knows the length of a month", () => {
        expect(daysInMonth(2026, 2)).toBe(28);
        expect(daysInMonth(2024, 2)).toBe(29);
        expect(daysInMonth(2026, 12)).toBe(31);
    });

    test("moves by months", () => {
        expect(addMonths("2026-12", 1)).toBe("2027-01");
        expect(addMonths("2026-01", -1)).toBe("2025-12");
        expect(addMonths("2026-12", -11)).toBe("2026-01");
        expect(monthsBetween("2026-11", "2027-02")).toEqual([
            "2026-11",
            "2026-12",
            "2027-01",
            "2027-02",
        ]);
    });

    test("clamps the day when the next month is shorter", () => {
        expect(addMonthsToDate("2026-01-31", 1)).toBe("2026-02-28");
        expect(addMonthsToDate("2026-12-14", 1)).toBe("2027-01-14");
    });

    test("finds the ends of a month", () => {
        expect(monthOf("2026-12-14")).toBe("2026-12");
        expect(monthStart("2026-12")).toBe("2026-12-01");
        expect(monthEnd("2026-02")).toBe("2026-02-28");
    });

    test("formats days and months for the screen", () => {
        expect(weekdayOf("2026-12-14")).toBe("Mon");
        expect(formatDay("2026-12-13")).toBe("Sun 13 Dec");
        expect(formatDayWithYear("2026-12-14")).toBe("Mon 14 Dec 2026");
        expect(formatMonth("2026-12")).toBe("December 2026");
        expect(formatDayHeading("2026-12-14", "2026-12-14")).toBe(
            "Today, Mon 14 Dec",
        );
        expect(formatDayHeading("2026-12-13", "2026-12-14")).toBe("Sun 13 Dec");
    });
});
