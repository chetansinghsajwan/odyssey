import { describe, expect, test } from "vitest";
import {
    computeRange,
    isRunningMonth,
    previousSpan,
    startingChoice,
    stepChoice,
} from "./range";

const today = "2026-12-14";

describe("computeRange", () => {
    test("a month is drawn by day and stops at today while it runs", () => {
        const range = computeRange(startingChoice("2026-12"), today);

        expect(range).toMatchObject({
            from: "2026-12-01",
            to: "2026-12-14",
            periodEnd: "2026-12-31",
            granularity: "day",
            view: "overview",
            title: "December 2026",
            isRunning: true,
            isEmpty: false,
        });
    });

    test("a finished month asks for all its days", () => {
        const range = computeRange(startingChoice("2026-11"), today);

        expect(range.to).toBe("2026-11-30");
        expect(range.isRunning).toBe(false);
    });

    test("six months and a year are drawn by month, ending at the anchor", () => {
        const six = computeRange(
            { ...startingChoice("2026-12"), kind: "six-months" },
            today,
        );
        const year = computeRange(
            { ...startingChoice("2026-12"), kind: "year" },
            today,
        );

        expect(six).toMatchObject({
            from: "2026-07-01",
            granularity: "month",
            view: "trends",
            title: "Jul to Dec 2026",
        });
        expect(year).toMatchObject({
            from: "2026-01-01",
            title: "Jan to Dec 2026",
        });
    });

    test("a trailing year across two years names both", () => {
        const year = computeRange(
            { ...startingChoice("2026-06"), kind: "year" },
            today,
        );

        expect(year.title).toBe("Jul 2025 to Jun 2026");
    });

    test("a future month is empty", () => {
        expect(computeRange(startingChoice("2027-03"), today).isEmpty).toBe(
            true,
        );
    });

    test("a short custom range is drawn by day and a long one by month", () => {
        const short = computeRange(
            {
                ...startingChoice("2026-12"),
                kind: "custom",
                customFrom: "2026-12-01",
                customTo: "2026-12-10",
            },
            today,
        );
        const long = computeRange(
            {
                ...startingChoice("2026-12"),
                kind: "custom",
                customFrom: "2026-01-01",
                customTo: "2026-12-10",
            },
            today,
        );

        expect(short).toMatchObject({
            granularity: "day",
            view: "overview",
            title: "1 Dec to 10 Dec 2026",
        });
        expect(long).toMatchObject({ granularity: "month", view: "trends" });
    });

    test("a custom range that runs backwards is empty", () => {
        const range = computeRange(
            {
                ...startingChoice("2026-12"),
                kind: "custom",
                customFrom: "2026-12-10",
                customTo: "2026-12-01",
            },
            today,
        );

        expect(range.isEmpty).toBe(true);
    });
});

describe("stepChoice", () => {
    test("moves by the length of the range", () => {
        expect(stepChoice(startingChoice("2026-12"), -1).anchor).toBe(
            "2026-11",
        );
        expect(
            stepChoice({ ...startingChoice("2026-12"), kind: "six-months" }, -1)
                .anchor,
        ).toBe("2026-06");
        expect(
            stepChoice({ ...startingChoice("2026-12"), kind: "year" }, 1)
                .anchor,
        ).toBe("2027-12");
    });

    test("does not move a custom range", () => {
        const custom = {
            ...startingChoice("2026-12"),
            kind: "custom" as const,
        };

        expect(stepChoice(custom, 1)).toBe(custom);
    });
});

describe("previousSpan", () => {
    test("compares with the same days of the month before", () => {
        const choice = startingChoice("2026-12");
        const span = previousSpan(choice, computeRange(choice, today));

        expect(span).toEqual({
            from: "2026-11-01",
            to: "2026-11-14",
            label: "1 Nov to 14 Nov",
        });
    });

    test("stops at the end of a shorter month", () => {
        const choice = startingChoice("2026-03");
        const span = previousSpan(choice, computeRange(choice, "2026-12-14"));

        expect(span?.to).toBe("2026-02-28");
    });

    test("has nothing for longer ranges", () => {
        const choice = { ...startingChoice("2026-12"), kind: "year" as const };

        expect(previousSpan(choice, computeRange(choice, today))).toBeNull();
    });
});

describe("isRunningMonth", () => {
    test("is true only for a month that ends after today", () => {
        expect(isRunningMonth("2026-12-01", today)).toBe(true);
        expect(isRunningMonth("2026-11-01", today)).toBe(false);
    });
});
