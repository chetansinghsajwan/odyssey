import { pad } from "../pad";

/**
 * Money is an integer count of minor units (paise for INR). It is never a float, so adding and
 * comparing amounts is exact. This module turns minor units into text for the screen and the text
 * a user types back into minor units.
 */

/** The number of minor units in one rupee. */
const minorPerRupee = 100;

/** The Unicode minus sign, used instead of a hyphen so that a sign lines up with the plus sign. */
const minusSign = "−";

/** The rupee sign. */
const rupeeSign = "₹";

/** Which sign a formatted amount carries. */
export type SignMode =
    /** A minus for a negative amount and nothing for the rest. */
    | "negative"
    /** A plus for a positive amount and a minus for a negative one. */
    | "always"
    /** No sign: the size of the amount only. */
    | "none";

/** How to format an amount of rupees. */
export type FormatOptions = {
    /** Show the paise. Without them the amount is rounded to a whole rupee, halves away from zero. */
    decimals?: boolean;

    /** Which sign to show. It defaults to `negative`. */
    sign?: SignMode;

    /** Put the rupee sign in front. It defaults to true. */
    symbol?: boolean;
};

/**
 * Groups the digits of a whole number the Indian way: the last three digits, then pairs, as in
 * 1,85,000 and 12,34,56,789.
 */
export function groupIndian(digits: string): string {
    if (digits.length <= 3) {
        return digits;
    }

    const head = digits.slice(0, -3);
    const tail = digits.slice(-3);
    const pairs = head.replace(/\B(?=(\d{2})+$)/g, ",");

    return `${pairs},${tail}`;
}

/**
 * Formats minor units as INR, such as `₹ 1,85,000.00` or `+₹ 500.00`. The amount is split with
 * integer arithmetic only, so no float ever touches the digits.
 */
export function formatInr(minor: number, options: FormatOptions = {}): string {
    const { decimals = true, sign = "negative", symbol = true } = options;

    let magnitude = Math.abs(minor);
    if (!decimals) {
        // Whole rupees: halves round away from zero, because the magnitude is rounded.
        magnitude =
            Math.floor((magnitude + minorPerRupee / 2) / minorPerRupee) *
            minorPerRupee;
    }

    const rupees = Math.floor(magnitude / minorPerRupee);
    const paise = magnitude % minorPerRupee;

    let text = groupIndian(String(rupees));
    if (decimals) {
        text += `.${pad(paise)}`;
    }

    const isNegative = minor < 0 && magnitude > 0;
    const isPositive = minor > 0 && magnitude > 0;

    let prefix = "";
    if (sign !== "none" && isNegative) {
        prefix = minusSign;
    }
    if (sign === "always" && isPositive) {
        prefix = "+";
    }

    return `${prefix}${symbol ? `${rupeeSign} ` : ""}${text}`;
}

/**
 * Formats minor units compactly for a chart axis: `0`, `500`, `50k`, `2L` (lakh) and `1.5Cr`
 * (crore). One decimal is kept when it is not zero. It is for axis labels only and rounds.
 */
export function formatCompactInr(minor: number): string {
    const rupees = Math.abs(minor) / minorPerRupee;
    const sign = minor < 0 ? minusSign : "";

    const steps: { size: number; suffix: string }[] = [
        { size: 10_000_000, suffix: "Cr" },
        { size: 100_000, suffix: "L" },
        { size: 1_000, suffix: "k" },
    ];

    for (const step of steps) {
        if (rupees >= step.size) {
            const scaled = Math.round((rupees / step.size) * 10) / 10;

            return `${sign}${scaled}${step.suffix}`;
        }
    }

    return `${sign}${Math.round(rupees)}`;
}

/** The result of reading an amount a user typed. */
export type ParsedAmount =
    | { ok: true; minor: number }
    | { ok: false; message: string };

/**
 * Reads an amount typed as text, such as `1,240.50`, `₹ 500` or `.5`, into minor units. It reads
 * the digits as text and joins them with integer arithmetic, so there is no float error. Commas in
 * the whole part and a leading rupee sign or `INR` are ignored. An amount is never rounded: more
 * than two decimals is rejected, so the user sees the problem instead of a changed value. A
 * negative amount is rejected, because the kind of the transaction says which way the money moves.
 */
export function parseAmount(text: string): ParsedAmount {
    const cleaned = text
        .trim()
        .replace(/^(?:₹|INR|Rs\.?)\s*/i, "")
        .replace(/\s+/g, "");

    if (cleaned === "") {
        return { ok: false, message: "Enter an amount." };
    }

    if (cleaned.startsWith("-") || cleaned.startsWith(minusSign)) {
        return { ok: false, message: "The amount cannot be negative." };
    }

    const [whole = "", fraction = "", ...rest] = cleaned.split(".");
    const wholeDigits = whole.replace(/,/g, "");

    const isValid =
        rest.length === 0 &&
        /^\d*$/.test(wholeDigits) &&
        /^\d*$/.test(fraction) &&
        (wholeDigits !== "" || fraction !== "");

    if (!isValid) {
        return {
            ok: false,
            message: "Enter the amount as digits, such as 1,240.50.",
        };
    }

    if (fraction.length > 2) {
        return { ok: false, message: "Use at most two decimal places." };
    }

    const minor =
        Number(wholeDigits === "" ? "0" : wholeDigits) * minorPerRupee +
        Number(fraction.padEnd(2, "0"));

    if (!Number.isSafeInteger(minor)) {
        return { ok: false, message: "That amount is too large." };
    }

    return { ok: true, minor };
}
