import { describe, expect, test } from "vitest";
import {
    currencyDigits,
    currencySymbol,
    formatCompactMoney,
    formatMoney,
    groupIndian,
    minorToText,
    parseAmount,
} from "./money";

describe("groupIndian", () => {
    test("groups the last three digits and then pairs", () => {
        expect(groupIndian("0")).toBe("0");
        expect(groupIndian("999")).toBe("999");
        expect(groupIndian("1000")).toBe("1,000");
        expect(groupIndian("185000")).toBe("1,85,000");
        expect(groupIndian("123456789")).toBe("12,34,56,789");
    });
});

describe("formatMoney in rupees", () => {
    test("shows the rupee sign, Indian grouping and two decimals", () => {
        expect(formatMoney(18_500_000)).toBe("₹ 1,85,000.00");
        expect(formatMoney(124_050)).toBe("₹ 1,240.50");
        expect(formatMoney(5)).toBe("₹ 0.05");
        expect(formatMoney(0)).toBe("₹ 0.00");
    });

    test("puts a minus before negatives, and a plus when asked", () => {
        expect(formatMoney(-50_000)).toBe("−₹ 500.00");
        expect(formatMoney(50_000)).toBe("₹ 500.00");
        expect(formatMoney(50_000, { sign: "always" })).toBe("+₹ 500.00");
        expect(formatMoney(-50_000, { sign: "always" })).toBe("−₹ 500.00");
        expect(formatMoney(0, { sign: "always" })).toBe("₹ 0.00");
        expect(formatMoney(-50_000, { sign: "none" })).toBe("₹ 500.00");
    });

    test("can leave out the paise and rounds halves away from zero", () => {
        expect(formatMoney(124_049, { decimals: false })).toBe("₹ 1,240");
        expect(formatMoney(124_050, { decimals: false })).toBe("₹ 1,241");
        expect(formatMoney(-124_050, { decimals: false })).toBe("−₹ 1,241");
    });

    test("shows no minus for a negative amount that rounds to zero", () => {
        expect(formatMoney(-40, { decimals: false })).toBe("₹ 0");
    });

    test("can leave out the symbol", () => {
        expect(formatMoney(124_050, { symbol: false })).toBe("1,240.50");
    });
});

describe("formatCompactMoney", () => {
    test("writes axis labels in thousands, lakh and crore", () => {
        expect(formatCompactMoney(0)).toBe("0");
        expect(formatCompactMoney(50_000)).toBe("500");
        expect(formatCompactMoney(5_000_000)).toBe("50k");
        expect(formatCompactMoney(250_000)).toBe("2.5k");
        expect(formatCompactMoney(20_000_000)).toBe("2L");
        expect(formatCompactMoney(15_000_000)).toBe("1.5L");
        expect(formatCompactMoney(1_000_000_000)).toBe("1Cr");
        expect(formatCompactMoney(-5_000_000)).toBe("−50k");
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

describe("currencyDigits and currencySymbol", () => {
    test("take the minor-unit digits and the sign from Intl", () => {
        expect(currencyDigits("USD")).toBe(2);
        expect(currencyDigits("INR")).toBe(2);
        expect(currencyDigits("JPY")).toBe(0);
        expect(currencyDigits("KWD")).toBe(3);
        expect(currencySymbol("USD")).toBe("$");
        expect(currencySymbol("INR")).toBe("₹");
    });

    test("fall back to two digits and the code for an unknown code", () => {
        expect(currencyDigits("NOPE")).toBe(2);
        expect(currencySymbol("NOPE")).toBe("NOPE");
    });
});

describe("formatMoney in other currencies", () => {
    test("writes dollars with a sign and thousands grouping", () => {
        expect(formatMoney(123_456, { currency: "USD" })).toBe("$1,234.56");
        expect(formatMoney(18_500_000, { currency: "USD" })).toBe(
            "$185,000.00",
        );
        expect(formatMoney(5, { currency: "USD" })).toBe("$0.05");
        expect(formatMoney(0, { currency: "USD" })).toBe("$0.00");
    });

    test("keeps the sign rules and the options", () => {
        expect(formatMoney(-50_000, { currency: "USD" })).toBe("−$500.00");
        expect(formatMoney(50_000, { currency: "USD", sign: "always" })).toBe(
            "+$500.00",
        );
        expect(formatMoney(-50_000, { currency: "USD", sign: "none" })).toBe(
            "$500.00",
        );
        expect(formatMoney(124_050, { currency: "USD", decimals: false })).toBe(
            "$1,241",
        );
        expect(formatMoney(124_049, { currency: "USD", decimals: false })).toBe(
            "$1,240",
        );
        expect(formatMoney(124_050, { currency: "USD", symbol: false })).toBe(
            "1,240.50",
        );
    });

    test("has no decimals for yen", () => {
        expect(formatMoney(1_234_567, { currency: "JPY" })).toBe("¥1,234,567");
        expect(formatMoney(-500, { currency: "JPY" })).toBe("−¥500");
        expect(formatMoney(1_200, { currency: "JPY", decimals: false })).toBe(
            "¥1,200",
        );
    });

    test("has three decimals where the currency has three", () => {
        expect(formatMoney(1_234_567, { currency: "KWD", symbol: false })).toBe(
            "1,234.567",
        );
    });

    test("puts a space after a symbol made of letters", () => {
        expect(formatMoney(12_345, { currency: "CHF" })).toBe("CHF 123.45");
        expect(formatMoney(12_345, { currency: "AED" })).toBe("AED 123.45");
    });

    test("tells the dollars of other countries apart", () => {
        expect(formatMoney(100, { currency: "AUD" })).toBe("A$1.00");
        expect(formatMoney(100, { currency: "EUR" })).toBe("€1.00");
        expect(formatMoney(100, { currency: "GBP" })).toBe("£1.00");
    });

    test("keeps lakh grouping for rupees only", () => {
        expect(formatMoney(18_500_000, { currency: "INR" })).toBe(
            "₹ 1,85,000.00",
        );
        expect(formatMoney(18_500_000, { currency: "EUR" })).toBe(
            "€185,000.00",
        );
    });

    test("follows the workspace currency when none is given", () => {
        expect(formatMoney(100)).toBe("₹ 1.00");
    });
});

describe("formatCompactMoney in other currencies", () => {
    test("writes thousands, millions and billions", () => {
        expect(formatCompactMoney(500_000, "USD")).toBe("5k");
        expect(formatCompactMoney(150_000_000, "USD")).toBe("1.5M");
        expect(formatCompactMoney(200_000_000_000, "USD")).toBe("2B");
        expect(formatCompactMoney(-5_000_000, "USD")).toBe("−50k");
    });

    test("counts whole yen", () => {
        expect(formatCompactMoney(5_000, "JPY")).toBe("5k");
    });
});

describe("minorToText", () => {
    test("writes the digits of the currency without grouping", () => {
        expect(minorToText(124_050, "INR")).toBe("1240.50");
        expect(minorToText(124_000, "USD")).toBe("1240");
        expect(minorToText(5, "USD")).toBe("0.05");
        expect(minorToText(1_200, "JPY")).toBe("1200");
        expect(minorToText(1_234_567, "KWD")).toBe("1234.567");
    });
});

describe("parseAmount in other currencies", () => {
    test("reads dollars and cents", () => {
        expect(parseAmount("$1,234.56", "USD")).toEqual({
            ok: true,
            minor: 123_456,
        });
        expect(parseAmount("USD 12", "USD")).toEqual({
            ok: true,
            minor: 1_200,
        });
        expect(parseAmount("0.29", "USD")).toEqual({ ok: true, minor: 29 });
    });

    test("reads whole yen and rejects decimals", () => {
        expect(parseAmount("1,200", "JPY")).toEqual({ ok: true, minor: 1_200 });
        expect(parseAmount("¥500", "JPY")).toEqual({ ok: true, minor: 500 });
        expect(parseAmount("1.5", "JPY")).toEqual({
            ok: false,
            message:
                "This currency has no decimal places. Enter a whole amount.",
        });
    });

    test("reads three decimals where the currency has three", () => {
        expect(parseAmount("1.234", "KWD")).toEqual({ ok: true, minor: 1_234 });
        expect(parseAmount("1.2345", "KWD")).toEqual({
            ok: false,
            message: "Use at most three decimal places.",
        });
    });

    test("does not read another currency's sign as part of the amount", () => {
        expect(parseAmount("₹ 5", "USD").ok).toBe(false);
    });

    test("still reads rupees with Rs", () => {
        expect(parseAmount("Rs. 99", "INR")).toEqual({
            ok: true,
            minor: 9_900,
        });
    });
});
