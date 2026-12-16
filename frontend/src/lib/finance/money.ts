import { displayCurrency } from "./currency.svelte";

/**
 * Money is an integer count of minor units (paise for INR, cents for USD, whole yen for JPY). It
 * is never a float, so adding and comparing amounts is exact. This module turns minor units into
 * text for the screen and the text a user types back into minor units, for any ISO 4217 currency.
 */

/** The Unicode minus sign, used instead of a hyphen so that a sign lines up with the plus sign. */
const minusSign = "−";

/** Rupees are grouped the Indian way (lakh and crore). Every other currency groups in thousands. */
const indianCurrency = "INR";

/** How a currency is written: its minor-unit digits and its symbol. */
type CurrencyFacts = { digits: number; symbol: string };

/** What was found for each currency, since asking Intl is slow compared with formatting. */
const facts = new Map<string, CurrencyFacts>();

/** Which sign a formatted amount carries. */
export type SignMode =
    /** A minus for a negative amount and nothing for the rest. */
    | "negative"
    /** A plus for a positive amount and a minus for a negative one. */
    | "always"
    /** No sign: the size of the amount only. */
    | "none";

/** How to format an amount of money. */
export type FormatOptions = {
    /** Show the minor units. Without them the amount is rounded to a whole unit, halves away from zero. */
    decimals?: boolean;

    /** Which sign to show. It defaults to `negative`. */
    sign?: SignMode;

    /** Put the currency sign in front. It defaults to true. */
    symbol?: boolean;

    /** The ISO 4217 code. It defaults to the workspace's currency. */
    currency?: string;
};

/** Asks Intl for the minor-unit digits and the symbol of a currency, falling back to 2 and the code. */
function factsOf(currency: string): CurrencyFacts {
    const known = facts.get(currency);
    if (known) {
        return known;
    }

    let found: CurrencyFacts = { digits: 2, symbol: currency };

    try {
        const format = new Intl.NumberFormat("en-US", {
            style: "currency",
            currency,
            currencyDisplay: "symbol",
        });
        const symbol = format
            .formatToParts(0)
            .find((part) => part.type === "currency")?.value;

        found = {
            digits: format.resolvedOptions().maximumFractionDigits ?? 2,
            symbol: symbol ?? currency,
        };
    } catch {
        // An unknown code is shown as itself with two digits.
    }

    facts.set(currency, found);

    return found;
}

/** The number of minor-unit digits of a currency: 2 for USD and INR, 0 for JPY, 3 for KWD. */
export function currencyDigits(currency: string): number {
    return factsOf(currency).digits;
}

/** The sign of a currency, such as `$` or `₹`, or its code when it has none. */
export function currencySymbol(currency: string): string {
    return factsOf(currency).symbol;
}

/** The number of minor units in one whole unit of a currency, such as 100 for INR. */
export function minorPerUnit(currency: string): number {
    return 10 ** currencyDigits(currency);
}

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

/** Groups the digits of a whole number in thousands, as in 1,234,567. */
export function groupWestern(digits: string): string {
    return digits.replace(/\B(?=(\d{3})+$)/g, ",");
}

/**
 * Formats minor units in a currency, such as `₹ 1,85,000.00`, `$1,234.56`, `¥1,200` or `+₹ 500.00`.
 * INR keeps lakh grouping and the rupee sign followed by a space. Every other currency groups in
 * thousands and takes its sign and its minor-unit digits from Intl, with a space after a symbol
 * that is letters, such as `CHF 5.00`. The amount is split with integer arithmetic only, so no
 * float ever touches the digits.
 */
export function formatMoney(
    minor: number,
    options: FormatOptions = {},
): string {
    const {
        decimals = true,
        sign = "negative",
        symbol = true,
        currency = displayCurrency.code,
    } = options;

    const { digits, symbol: currencySign } = factsOf(currency);
    const scale = 10 ** digits;

    let magnitude = Math.abs(minor);
    if (!decimals) {
        // Whole units: halves round away from zero, because the magnitude is rounded.
        magnitude = Math.floor((magnitude + scale / 2) / scale) * scale;
    }

    const whole = String(Math.floor(magnitude / scale));
    const grouped =
        currency === indianCurrency ? groupIndian(whole) : groupWestern(whole);

    let text = grouped;
    if (decimals && digits > 0) {
        text += `.${String(magnitude % scale).padStart(digits, "0")}`;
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

    // A symbol made of letters, such as CHF, needs a space. INR keeps its space by design.
    const needsSpace =
        currency === indianCurrency || /\p{L}$/u.test(currencySign);
    const front = symbol ? `${currencySign}${needsSpace ? " " : ""}` : "";

    return `${prefix}${front}${text}`;
}

/**
 * Formats minor units compactly for a chart axis: `0`, `500`, `50k` and then `2L` (lakh) and
 * `1.5Cr` (crore) for rupees, or `2M` and `1.5B` for other currencies. One decimal is kept when it
 * is not zero. It is for axis labels only and rounds.
 */
export function formatCompactMoney(
    minor: number,
    currency: string = displayCurrency.code,
): string {
    const units = Math.abs(minor) / minorPerUnit(currency);
    const sign = minor < 0 ? minusSign : "";

    const steps: { size: number; suffix: string }[] =
        currency === indianCurrency
            ? [
                  { size: 10_000_000, suffix: "Cr" },
                  { size: 100_000, suffix: "L" },
                  { size: 1_000, suffix: "k" },
              ]
            : [
                  { size: 1_000_000_000, suffix: "B" },
                  { size: 1_000_000, suffix: "M" },
                  { size: 1_000, suffix: "k" },
              ];

    for (const step of steps) {
        if (units >= step.size) {
            const scaled = Math.round((units / step.size) * 10) / 10;

            return `${sign}${scaled}${step.suffix}`;
        }
    }

    return `${sign}${Math.round(units)}`;
}

/**
 * Writes minor units as the text of an amount field, such as `1240.50`, with no grouping and no
 * needless zeros: `1240` for a whole amount.
 */
export function minorToText(
    minor: number,
    currency: string = displayCurrency.code,
): string {
    const digits = currencyDigits(currency);
    const scale = 10 ** digits;
    const whole = Math.floor(minor / scale);
    const rest = minor % scale;

    return rest === 0
        ? String(whole)
        : `${whole}.${String(rest).padStart(digits, "0")}`;
}

/** The result of reading an amount a user typed. */
export type ParsedAmount =
    | { ok: true; minor: number }
    | { ok: false; message: string };

/** Escapes text for use inside a regular expression. */
function escaped(text: string): string {
    return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/** Writes how many decimal places a currency takes, for the message about too many. */
function decimalPlacesMessage(digits: number): string {
    if (digits === 0) {
        return "This currency has no decimal places. Enter a whole amount.";
    }

    const words = ["no", "one", "two", "three", "four"];
    const count = words[digits] ?? String(digits);

    return `Use at most ${count} decimal ${digits === 1 ? "place" : "places"}.`;
}

/**
 * Reads an amount typed as text, such as `1,240.50`, `₹ 500` or `.5`, into minor units of a
 * currency. It reads the digits as text and joins them with integer arithmetic, so there is no
 * float error. Commas in the whole part and a leading currency sign or code are ignored. An
 * amount is never rounded: more decimals than the currency has is rejected, so the user sees the
 * problem instead of a changed value. A negative amount is rejected, because the kind of the
 * transaction says which way the money moves.
 */
export function parseAmount(
    text: string,
    currency: string = displayCurrency.code,
): ParsedAmount {
    const { digits, symbol } = factsOf(currency);
    const prefixes = [escaped(symbol), escaped(currency)];
    if (currency === indianCurrency) {
        prefixes.push("Rs\\.?");
    }

    const cleaned = text
        .trim()
        .replace(new RegExp(`^(?:${prefixes.join("|")})\\s*`, "i"), "")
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

    if (fraction.length > digits) {
        return { ok: false, message: decimalPlacesMessage(digits) };
    }

    const minor =
        Number(wholeDigits === "" ? "0" : wholeDigits) * 10 ** digits +
        Number(fraction.padEnd(digits, "0") || "0");

    if (!Number.isSafeInteger(minor)) {
        return { ok: false, message: "That amount is too large." };
    }

    return { ok: true, minor };
}
