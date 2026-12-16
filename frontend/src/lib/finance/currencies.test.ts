import { describe, expect, test } from "vitest";
import { commonCurrencies, currencyLabel, currencyOptions } from "./currencies";

describe("currencyLabel", () => {
    test("writes the code and the English name", () => {
        expect(currencyLabel("USD")).toBe("USD - US Dollar");
        expect(currencyLabel("INR")).toBe("INR - Indian Rupee");
    });

    test("writes an unknown code as itself", () => {
        expect(currencyLabel("ZZZ")).toBe("ZZZ");
    });
});

describe("currencyOptions", () => {
    test("offers the common currencies in order", () => {
        expect(currencyOptions([]).map((o) => o.value)).toEqual(
            commonCurrencies,
        );
    });

    test("adds the currencies in use and the selected one once", () => {
        const codes = currencyOptions(["SEK", "USD", "SEK"], "NOK").map(
            (o) => o.value,
        );

        expect(codes.slice(0, commonCurrencies.length)).toEqual(
            commonCurrencies,
        );
        expect(codes.slice(commonCurrencies.length)).toEqual(["SEK", "NOK"]);
    });

    test("offers more codes when extended, without repeating any", () => {
        const codes = currencyOptions(["SEK"], "", true).map((o) => o.value);

        expect(codes).toContain("NZD");
        expect(codes.filter((code) => code === "SEK")).toHaveLength(1);
        expect(new Set(codes).size).toBe(codes.length);
    });
});
