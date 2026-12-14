import { describe, expect, test } from "vitest";
import {
    formatDay,
    formatDayAndTime,
    formatHours,
    formatShortDate,
    formatWhen,
} from "./format";

/** Builds a timestamp from local date parts, so the test does not depend on the time zone. */
function local(
    year: number,
    month: number,
    day: number,
    hour = 0,
    minute = 0,
): string {
    return new Date(year, month - 1, day, hour, minute).toISOString();
}

describe("formatDay", () => {
    test("gives weekday, day and month", () => {
        expect(formatDay(local(2026, 12, 14))).toBe("Mon 14 Dec");
    });

    test("gives nothing for a missing timestamp", () => {
        expect(formatDay(undefined)).toBe("");
    });
});

describe("formatDayAndTime", () => {
    test("adds the year and the time of day", () => {
        expect(formatDayAndTime(local(2026, 12, 14, 9, 30))).toBe(
            "Mon 14 Dec 2026, 9:30",
        );
    });
});

describe("formatShortDate and formatWhen", () => {
    test("write the day and month", () => {
        expect(formatShortDate(local(2026, 12, 9))).toBe("9 Dec");
    });

    test("say today for the current day", () => {
        const now = new Date(2026, 11, 14, 15, 0);

        expect(formatWhen(local(2026, 12, 14, 8), now)).toBe("today");
        expect(formatWhen(local(2026, 12, 9, 8), now)).toBe("9 Dec");
    });
});

describe("formatHours", () => {
    test("drops needless decimals", () => {
        expect(formatHours(12)).toBe("12");
        expect(formatHours(1.5)).toBe("1.5");
        expect(formatHours(1.333333)).toBe("1.33");
    });

    test("shows a dash when there is no duration", () => {
        expect(formatHours(undefined)).toBe("-");
    });
});
