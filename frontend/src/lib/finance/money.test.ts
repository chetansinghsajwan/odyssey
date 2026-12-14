import { describe, expect, test } from "vitest";
import { formatCompactInr, formatInr, groupIndian, parseAmount } from "./money";

describe("groupIndian", () => {
    test("groups the last three digits and then pairs", () => {
        expect(groupIndian("0")).toBe("0");
        expect(groupIndian("999")).toBe("999");
        expect(groupIndian("1000")).toBe("1,000");
        expect(groupIndian("185000")).toBe("1,85,000");
        expect(groupIndian("123456789")).toBe("12,34,56,789");
    });
});

describe("formatInr", () => {
    test("shows the rupee sign, Indian grouping and two decimals", () => {
        expect(formatInr(18_500_000)).toBe("₹ 1,85,000.00");
        expect(formatInr(124_050)).toBe("₹ 1,240.50");
        expect(formatInr(5)).toBe("₹ 0.05");
        expect(formatInr(0)).toBe("₹ 0.00");
    });

    test("puts a minus before negatives, and a plus when asked", () => {
        expect(formatInr(-50_000)).toBe("−₹ 500.00");
        expect(formatInr(50_000)).toBe("₹ 500.00");
        expect(formatInr(50_000, { sign: "always" })).toBe("+₹ 500.00");
        expect(formatInr(-50_000, { sign: "always" })).toBe("−₹ 500.00");
        expect(formatInr(0, { sign: "always" })).toBe("₹ 0.00");
        expect(formatInr(-50_000, { sign: "none" })).toBe("₹ 500.00");
    });

    test("can leave out the paise and rounds halves away from zero", () => {
        expect(formatInr(124_049, { decimals: false })).toBe("₹ 1,240");
        expect(formatInr(124_050, { decimals: false })).toBe("₹ 1,241");
        expect(formatInr(-124_050, { decimals: false })).toBe("−₹ 1,241");
    });

    test("shows no minus for a negative amount that rounds to zero", () => {
        expect(formatInr(-40, { decimals: false })).toBe("₹ 0");
    });

    test("can leave out the symbol", () => {
        expect(formatInr(124_050, { symbol: false })).toBe("1,240.50");
    });
});

describe("formatCompactInr", () => {
    test("writes axis labels in thousands, lakh and crore", () => {
        expect(formatCompactInr(0)).toBe("0");
        expect(formatCompactInr(50_000)).toBe("500");
        expect(formatCompactInr(5_000_000)).toBe("50k");
        expect(formatCompactInr(250_000)).toBe("2.5k");
        expect(formatCompactInr(20_000_000)).toBe("2L");
        expect(formatCompactInr(15_000_000)).toBe("1.5L");
        expect(formatCompactInr(1_000_000_000)).toBe("1Cr");
        expect(formatCompactInr(-5_000_000)).toBe("−50k");
    });
});

describe("parseAmount", () => {
    test("reads rupees and paise into minor units", () => {
        expect(parseAmount("1,240.50")).toEqual({ ok: true, minor: 124_050 });
        expect(parseAmount("500")).toEqual({ ok: true, minor: 50_000 });
        expect(parseAmount("0.05")).toEqual({ ok: true, minor: 5 });
        expect(parseAmount(".5")).toEqual({ ok: true, minor: 50 });
        expect(parseAmount("5.")).toEqual({ ok: true, minor: 500 });
        expect(parseAmount("1,85,000")).toEqual({
            ok: true,
            minor: 18_500_000,
        });
    });

    test("ignores a rupee sign, INR and spaces", () => {
        expect(parseAmount("₹ 1,240.5")).toEqual({ ok: true, minor: 124_050 });
        expect(parseAmount(" INR 99 ")).toEqual({ ok: true, minor: 9_900 });
    });

    test("has no float error where floats would round wrongly", () => {
        // 0.29 * 100 is 28.999999999999996 as a float.
        expect(parseAmount("0.29")).toEqual({ ok: true, minor: 29 });
        expect(parseAmount("1.15")).toEqual({ ok: true, minor: 115 });
        expect(parseAmount("19.99")).toEqual({ ok: true, minor: 1_999 });
    });

    test("never rounds: three decimals is an error", () => {
        expect(parseAmount("1.005")).toEqual({
            ok: false,
            message: "Use at most two decimal places.",
        });
    });

    test("rejects empty, negative, unreadable and huge input", () => {
        expect(parseAmount("").ok).toBe(false);
        expect(parseAmount("  ").ok).toBe(false);
        expect(parseAmount("-5").ok).toBe(false);
        expect(parseAmount("abc").ok).toBe(false);
        expect(parseAmount("1.2.3").ok).toBe(false);
        expect(parseAmount("1.2,3").ok).toBe(false);
        expect(parseAmount(".").ok).toBe(false);
        expect(parseAmount("99999999999999999999").ok).toBe(false);
    });
});
