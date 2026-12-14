import { describe, expect, test } from "vitest";
import { formatMoment, fromInputValue, toInputValue } from "./dates";

describe("toInputValue and fromInputValue", () => {
    test("round-trip a moment without losing it", () => {
        const moment = "2026-12-14T03:30:00.000Z";

        expect(fromInputValue(toInputValue(moment))).toBe(moment);
    });

    test("show a missing timestamp as an empty input", () => {
        expect(toInputValue(undefined)).toBe("");
    });

    test("leave a field out when the input is empty or unreadable", () => {
        expect(fromInputValue("")).toBeUndefined();
        expect(fromInputValue("not a date")).toBeUndefined();
    });

    test("use the text format a datetime-local input expects", () => {
        expect(toInputValue("2026-12-14T03:30:00.000Z")).toMatch(
            /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/,
        );
    });
});

describe("formatMoment", () => {
    test("gives readable text", () => {
        expect(formatMoment("2026-12-14T03:30:00.000Z")).toMatch(/Dec/);
    });
});
