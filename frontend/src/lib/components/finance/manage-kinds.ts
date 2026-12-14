import type { AccountKind } from "#lib/finance/types.ts";

/** The kinds of account, with the names shown in the lists and the forms. */
export const accountKinds: { value: AccountKind; label: string }[] = [
    { value: "bank", label: "Bank account" },
    { value: "cash", label: "Cash" },
    { value: "credit_card", label: "Credit card" },
    { value: "wallet", label: "Wallet" },
];

/** Returns the name of an account kind. */
export function accountKindLabel(kind: AccountKind): string {
    return accountKinds.find((entry) => entry.value === kind)?.label ?? kind;
}
