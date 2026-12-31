import { describe, expect, test } from "vitest";
import {
    formatClock,
    formatDuration,
    parseDuration,
    timerSeconds,
} from "./durations";

describe("formatClock", () => {
    test("writes hours, minutes and seconds", () => {
        expect(formatClock(0)).toBe("0:00:00");
        expect(formatClock(3725)).toBe("1:02:05");
    });

    test("does not go below zero", () => {
        expect(formatClock(-5)).toBe("0:00:00");
    });
});

describe("timerSeconds", () => {
    const now = new Date("2026-12-31T10:00:00Z").getTime();

    test("counts from the start, leaving out the earlier pauses", () => {
        expect(
            timerSeconds(
                { startedAt: "2026-12-31T09:00:00Z", pausedSeconds: 600 },
                now,
            ),
        ).toBe(3000);
    });

    test("stands still while paused", () => {
        const timer = {
            startedAt: "2026-12-31T09:00:00Z",
            pausedAt: "2026-12-31T09:30:00Z",
            pausedSeconds: 0,
        };

        expect(timerSeconds(timer, now)).toBe(1800);
    });

    test("does not go below zero", () => {
        expect(
            timerSeconds(
                { startedAt: "2026-12-31T10:00:05Z", pausedSeconds: 0 },
                now,
            ),
        ).toBe(0);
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
