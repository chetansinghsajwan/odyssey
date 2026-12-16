/** One choice in a currency dropdown. */
export type CurrencyOption = { value: string; label: string };

/** The currencies a workspace offers first, in the order owners chose. */
export const commonCurrencies = [
    "USD",
    "INR",
    "EUR",
    "GBP",
    "JPY",
    "AUD",
    "CAD",
    "CHF",
    "SGD",
    "AED",
    "CNY",
];

/** More ISO 4217 codes for an account or a budget, after the common ones. */
const moreCurrencies = [
    "BRL",
    "DKK",
    "HKD",
    "IDR",
    "KRW",
    "MXN",
    "MYR",
    "NOK",
    "NZD",
    "PHP",
    "PLN",
    "SAR",
    "SEK",
    "THB",
    "TRY",
    "ZAR",
];

/** The English names of currencies, or null where the platform has none. */
const names = (() => {
    try {
        return new Intl.DisplayNames(["en"], { type: "currency" });
    } catch {
        return null;
    }
})();

/** Writes a currency for a dropdown, such as `USD - US Dollar`. */
export function currencyLabel(code: string): string {
    let name: string | undefined;

    try {
        name = names?.of(code);
    } catch {
        // An unknown code has no name, and shows as itself.
    }

    return name && name !== code ? `${code} - ${name}` : code;
}

/**
 * Builds the choices of a currency dropdown: the common currencies (and the rest of the ISO list
 * when `extended`), then any code that is already in use or selected and not in the list, so an
 * existing value always has its own option. Each code appears once.
 */
export function currencyOptions(
    inUse: Iterable<string>,
    selected = "",
    extended = false,
): CurrencyOption[] {
    const codes = new Set([
        ...commonCurrencies,
        ...(extended ? moreCurrencies : []),
    ]);

    for (const code of [...inUse, selected]) {
        if (code !== "") {
            codes.add(code);
        }
    }

    return [...codes].map((code) => ({
        value: code,
        label: currencyLabel(code),
    }));
}
