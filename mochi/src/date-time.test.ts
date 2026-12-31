import { describe, expect, test } from "vitest";
import { joinDateTime, splitDateTime, twoDigits } from "./date-time.ts";

describe("splitDateTime", () => {
    test("splits a value into the date, hour and minute", () => {
        expect(splitDateTime("2026-12-15T09:30")).toEqual({
            date: "2026-12-15",
            hour: "09",
            minute: "30",
        });
    });

    test("gives empty parts for no value", () => {
        expect(splitDateTime("")).toEqual({ date: "", hour: "", minute: "" });
    });
});

describe("joinDateTime", () => {
    test("joins the parts", () => {
        expect(
            joinDateTime({ date: "2026-12-15", hour: "17", minute: "05" }),
        ).toBe("2026-12-15T17:05");
    });

    test("uses the default time when only the date is chosen", () => {
        expect(joinDateTime({ date: "2026-12-15", hour: "", minute: "" })).toBe(
            "2026-12-15T09:00",
        );
    });

    test("has no value without a date", () => {
        expect(joinDateTime({ date: "", hour: "09", minute: "00" })).toBe("");
    });
});

describe("twoDigits", () => {
    test("counts from 00", () => {
        expect(twoDigits(3)).toEqual(["00", "01", "02"]);
        expect(twoDigits(24)).toHaveLength(24);
    });
});
