import { type IsoDate, isIsoDate } from "./dates";
import { parseAmount } from "./money";
import type {
    Frequency,
    Transaction,
    TransactionInput,
    TransactionKind,
} from "./types";

/** What the transaction dialog holds while the user types. */
export type TxFields = {
    kind: TransactionKind;

    /** The amount as typed, such as `1,240.50`. */
    amountText: string;
    date: IsoDate;
    accountId: string;

    /** The account a transfer pays into. It is only used for a transfer. */
    toAccountId: string;

    /** The category, or an empty string for none. It is not used for a transfer. */
    categoryId: string;
    payee: string;
    note: string;
    tagIds: string[];

    /** How often it repeats, or an empty string for not at all. It is only used when creating. */
    repeat: Frequency | "";
};

/** What a form asks the server for when it is valid. */
export type BuildResult =
    | { ok: true; input: TransactionInput }
    | { ok: false; message: string };

/** Returns an empty form for a new expense on a day and an account. */
export function emptyFields(date: IsoDate, accountId: string): TxFields {
    return {
        kind: "expense",
        amountText: "",
        date,
        accountId,
        toAccountId: "",
        categoryId: "",
        payee: "",
        note: "",
        tagIds: [],
        repeat: "",
    };
}

/** Writes minor units as the text of the amount field, such as `1240.50`, with no grouping. */
export function amountToText(amountMinor: number): string {
    const rupees = Math.floor(amountMinor / 100);
    const paise = amountMinor % 100;

    return paise === 0
        ? String(rupees)
        : `${rupees}.${String(paise).padStart(2, "0")}`;
}

/** Fills the form from a transaction that is being edited. */
export function fieldsFromTransaction(tx: Transaction): TxFields {
    return {
        kind: tx.kind,
        amountText: amountToText(tx.amountMinor),
        date: tx.occurredOn,
        accountId: tx.accountId,
        toAccountId: tx.toAccountId ?? "",
        categoryId: tx.categoryId ?? "",
        payee: tx.payee,
        note: tx.note,
        tagIds: [...tx.tagIds],
        repeat: "",
    };
}

/**
 * Checks the form and builds what the server is sent. A transfer sends its target account and no
 * category, and the other kinds send the category and no target. The repeat is sent only when
 * creating, because the server ignores it on an edit. The server checks the rest, such as the
 * currencies matching, and its message is shown beside the form.
 */
export function buildInput(
    fields: TxFields,
    mode: "create" | "edit",
): BuildResult {
    const amount = parseAmount(fields.amountText);
    if (!amount.ok) {
        return amount;
    }

    if (amount.minor <= 0) {
        return { ok: false, message: "The amount must be above zero." };
    }

    if (!isIsoDate(fields.date)) {
        return { ok: false, message: "Choose a date." };
    }

    if (fields.accountId === "") {
        return { ok: false, message: "Choose an account." };
    }

    const input: TransactionInput = {
        kind: fields.kind,
        amountMinor: amount.minor,
        occurredOn: fields.date,
        accountId: fields.accountId,
        payee: fields.payee.trim(),
        note: fields.note.trim(),
        tagIds: fields.tagIds,
    };

    if (fields.kind === "transfer") {
        if (fields.toAccountId === "") {
            return {
                ok: false,
                message: "Choose the account the money goes to.",
            };
        }

        if (fields.toAccountId === fields.accountId) {
            return {
                ok: false,
                message: "A transfer needs two different accounts.",
            };
        }

        input.toAccountId = fields.toAccountId;
    } else if (fields.categoryId !== "") {
        input.categoryId = fields.categoryId;
    }

    if (mode === "create" && fields.repeat !== "") {
        input.repeat = fields.repeat;
    }

    return { ok: true, input };
}
