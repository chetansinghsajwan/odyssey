import { describe, expect, test } from "vitest";
import {
    buildRange,
    chartWidth,
    dayIndexOf,
    dayPositionOf,
    dayWidths,
    headerCells,
    isWeekendDay,
    timeAtDayPosition,
    xOfTime,
} from "./scale";

/** Builds a local time. */
function at(day: number, hour = 0, minute = 0, month = 11): Date {
    return new Date(2026, month, day, hour, minute);
}

describe("buildRange", () => {
    test("starts on a Monday and covers whole weeks", () => {
        const range = buildRange([], at(16));

        expect(range.start.getDay()).toBe(1);
        expect(range.dayCount % 7).toBe(0);
    });

    test("covers today and every task with a margin", () => {
        const range = buildRange(
            [{ start: at(1, 0, 0, 10).getTime(), end: at(10).getTime() }],
            at(16),
        );

        expect(dayIndexOf(range, at(1, 0, 0, 10))).toBeGreaterThanOrEqual(0);
        expect(dayIndexOf(range, at(16))).toBeLessThan(range.dayCount);
    });
});

describe("dayPositionOf and timeAtDayPosition", () => {
    const range = buildRange([], at(16));

    test("puts 09:00 at the start of a day and 17:00 at the end", () => {
        const day = dayIndexOf(range, at(16));

        expect(dayPositionOf(range, at(16, 9))).toBe(day);
        expect(dayPositionOf(range, at(16, 13))).toBe(day + 0.5);
        expect(dayPositionOf(range, at(16, 17))).toBe(day + 1);
    });

    test("clamps times outside the working day", () => {
        const day = dayIndexOf(range, at(16));

        expect(dayPositionOf(range, at(16, 7))).toBe(day);
        expect(dayPositionOf(range, at(16, 20))).toBe(day + 1);
    });

    test("reverses a position inside the working day", () => {
        const position = dayPositionOf(range, at(16, 11, 30));

        expect(timeAtDayPosition(range, position).getTime()).toBe(
            at(16, 11, 30).getTime(),
        );
    });

    test("turns a position into pixels", () => {
        expect(xOfTime(range, at(16, 13), dayWidths.day)).toBe(
            (dayIndexOf(range, at(16)) + 0.5) * dayWidths.day,
        );
    });
});

describe("isWeekendDay", () => {
    test("marks Saturday and Sunday only", () => {
        const range = buildRange([], at(16));
        const flags = Array.from({ length: 7 }, (_, day) =>
            isWeekendDay(range, day),
        );

        expect(flags).toEqual([false, false, false, false, false, true, true]);
    });
});

describe("headerCells", () => {
    const range = buildRange([], at(16));

    test("day zoom has a cell for each day and a label for each week", () => {
        const header = headerCells(range, "day");

        expect(header.minor).toHaveLength(range.dayCount);
        expect(header.major).toHaveLength(range.dayCount / 7);
        expect(header.major[0].width).toBe(7 * dayWidths.day);
        expect(header.minor.filter((cell) => cell.isWeekend)).toHaveLength(
            (range.dayCount / 7) * 2,
        );
    });

    test("week zoom has month labels over week cells", () => {
        const header = headerCells(range, "week");

        expect(header.minor).toHaveLength(range.dayCount / 7);
        expect(header.major[0].label).toMatch(/^[A-Z][a-z]{2} 2026$/);
    });

    test("month zoom has years over months and fills the chart", () => {
        const header = headerCells(range, "month");
        const total = header.minor.reduce((sum, cell) => sum + cell.width, 0);

        expect(total).toBe(chartWidth(range, dayWidths.month));
    });
});
