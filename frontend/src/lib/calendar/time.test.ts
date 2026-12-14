import { afterAll, beforeAll, describe, expect, test, vi } from "vitest";
import { formatMinute, localDateOf, minuteOfDay, shiftLocal } from "./time";

describe("local time", () => {
    test("reads the day and the minute on the wall clock", () => {
        const moment = new Date(2026, 11, 14, 9, 30).toISOString();

        expect(localDateOf(moment)).toBe("2026-12-14");
        expect(minuteOfDay(moment)).toBe(9 * 60 + 30);
    });

    test("a moment just before midnight is still that day", () => {
        expect(localDateOf(new Date(2026, 11, 14, 23, 59))).toBe("2026-12-14");
    });

    test("formats a time of day", () => {
        expect(formatMinute(0)).toBe("0:00");
        expect(formatMinute(9 * 60 + 5)).toBe("9:05");
        expect(formatMinute(1440)).toBe("24:00");
    });
});

describe("shiftLocal", () => {
    // A zone that changes its clocks on 29 March and 25 October 2026, so the test is the same
    // wherever it runs.
    beforeAll(() => {
        vi.stubEnv("TZ", "Europe/London");
    });

    afterAll(() => {
        vi.unstubAllEnvs();
    });

    test("moves by days and keeps the time of day", () => {
        const moved = new Date(
            shiftLocal(new Date(2026, 11, 14, 9, 30).toISOString(), 3),
        );

        expect(moved.getDate()).toBe(17);
        expect(moved.getHours()).toBe(9);
        expect(moved.getMinutes()).toBe(30);
    });

    test("crosses the end of a month and of a year", () => {
        const month = new Date(
            shiftLocal(new Date(2026, 0, 31, 9).toISOString(), 1),
        );
        const year = new Date(
            shiftLocal(new Date(2026, 11, 31, 18).toISOString(), 1),
        );

        expect([month.getMonth(), month.getDate()]).toEqual([1, 1]);
        expect([year.getFullYear(), year.getMonth(), year.getDate()]).toEqual([
            2027, 0, 1,
        ]);
    });

    test("moves by minutes across midnight", () => {
        const moved = new Date(
            shiftLocal(new Date(2026, 11, 14, 23, 45).toISOString(), 0, 30),
        );

        expect([moved.getDate(), moved.getHours(), moved.getMinutes()]).toEqual(
            [15, 0, 15],
        );
    });

    test("a day later keeps the time of day across a daylight saving change", () => {
        // 24 hours after 09:00 on 28 March is 10:00 on the 29th in London, and 24 hours before
        // 09:00 on 25 October would be 08:00.
        expect(new Date(2026, 2, 29, 12).getTimezoneOffset()).toBe(-60);

        const before = new Date(2026, 2, 28, 9, 0);
        const after = new Date(shiftLocal(before.toISOString(), 1));
        const back = new Date(
            shiftLocal(new Date(2026, 9, 24, 9, 0).toISOString(), 1),
        );

        expect([after.getDate(), after.getHours()]).toEqual([29, 9]);
        expect([back.getDate(), back.getHours()]).toEqual([25, 9]);
    });
});
