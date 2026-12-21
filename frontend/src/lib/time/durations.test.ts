import { describe, expect, test } from "vitest";
import { formatClock, formatDuration, parseDuration } from "./durations";

describe("formatClock", () => {
    test("writes hours, minutes and seconds", () => {
        expect(formatClock(0)).toBe("0:00:00");
        expect(formatClock(3725)).toBe("1:02:05");
    });

    test("does not go below zero", () => {
        expect(formatClock(-5)).toBe("0:00:00");
    });
});

describe("formatDuration", () => {
    test("writes hours and minutes", () => {
        expect(formatDuration(5400)).toBe("1h 30m");
        expect(formatDuration(7200)).toBe("2h");
        expect(formatDuration(2700)).toBe("45m");
    });

    test("writes seconds under a minute", () => {
        expect(formatDuration(20)).toBe("20s");
    });
});

describe("parseDuration", () => {
    test("reads the forms the hint lists", () => {
        expect(parseDuration("1:30")).toBe(5400);
        expect(parseDuration("1h 30m")).toBe(5400);
        expect(parseDuration("90m")).toBe(5400);
        expect(parseDuration("1.5h")).toBe(5400);
        expect(parseDuration("45")).toBe(2700);
    });

    test("rejects empty, zero and unreadable text", () => {
        expect(parseDuration("")).toBeNull();
        expect(parseDuration("0")).toBeNull();
        expect(parseDuration("0:00")).toBeNull();
        expect(parseDuration("soon")).toBeNull();
        expect(parseDuration("1:75")).toBeNull();
    });
});
