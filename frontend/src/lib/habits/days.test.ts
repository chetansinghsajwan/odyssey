import { describe, expect, test } from "vitest";
import { lastDays, streakOf } from "./days";

describe("lastDays", () => {
    test("ends on today, oldest first", () => {
        expect(lastDays(3, "2026-03-01")).toEqual([
            "2026-02-27",
            "2026-02-28",
            "2026-03-01",
        ]);
    });
});

describe("streakOf", () => {
    test("counts the days in a row up to today", () => {
        expect(
            streakOf(["2026-12-16", "2026-12-17", "2026-12-18"], "2026-12-18"),
        ).toBe(3);
    });

    test("keeps a streak alive when today is not done yet", () => {
        expect(streakOf(["2026-12-16", "2026-12-17"], "2026-12-18")).toBe(2);
    });

    test("is zero after a missed day", () => {
        expect(streakOf(["2026-12-15", "2026-12-16"], "2026-12-18")).toBe(0);
    });

    test("stops at a gap", () => {
        expect(
            streakOf(["2026-12-14", "2026-12-17", "2026-12-18"], "2026-12-18"),
        ).toBe(2);
    });
});
