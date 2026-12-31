import { type IsoDate, isIsoDate } from "@odyssey/mochi/dates.ts";
import { minorToText, parseAmount } from "./money";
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

    /** The project, or an empty string for none. */
    projectId: string;
    payee: string;
    note: string;
    tagIds: string[];

    /** How often it repeats, or an empty string for not at all. It is only used when creating. */
    repeat: Frequency | "";
};

/** What a form asks the server for when it is valid. */
/** A form field a failed check points at, so its message shows under that field. */
export type TxField = "amount" | "date" | "account" | "toAccount";

export type BuildResult =
    | { ok: true; input: TransactionInput }
    | { ok: false; message: string; field: TxField };

/** Returns an empty form for a new expense on a day and an account. */
export function emptyFields(date: IsoDate, accountId: string): TxFields {
    return {
        kind: "expense",
        amountText: "",
        date,
        accountId,
        toAccountId: "",
        categoryId: "",
        projectId: "",
        payee: "",
        note: "",
        tagIds: [],
        repeat: "",
    };
}

/** Writes minor units as the text of the amount field, such as `1240.50`, with no grouping. */
export function amountToText(amountMinor: number, currency: string): string {
    return minorToText(amountMinor, currency);
}

/** Fills the form from a transaction that is being edited. */
export function fieldsFromTransaction(tx: Transaction): TxFields {
    return {
        kind: tx.kind,
        amountText: amountToText(tx.amountMinor, tx.currencyCode),
        date: tx.occurredOn,
        accountId: tx.accountId,
        toAccountId: tx.toAccountId ?? "",
        categoryId: tx.categoryId ?? "",
        projectId: tx.projectId ?? "",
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
 * currencies matching, and its message is shown beside the form. The amount is read in the
 * currency of the account it leaves.
 */
export function buildInput(
    fields: TxFields,
    mode: "create" | "edit",
    currency: string,
): BuildResult {
    const amount = parseAmount(fields.amountText, currency);
    if (!amount.ok) {
        return { ok: false, message: amount.message, field: "amount" };
    }

    if (amount.minor <= 0) {
        return {
            ok: false,
            message: "The amount must be above zero.",
            field: "amount",
        };
    }

    if (!isIsoDate(fields.date)) {
        return { ok: false, message: "Choose a date.", field: "date" };
    }

    if (fields.accountId === "") {
        return { ok: false, message: "Choose an account.", field: "account" };
    }

    const input: TransactionInput = {
        kind: fields.kind,
        amountMinor: amount.minor,
        occurredOn: fields.date,
        accountId: fields.accountId,
        projectId: fields.projectId === "" ? undefined : fields.projectId,
        payee: fields.payee.trim(),
        note: fields.note.trim(),
        tagIds: fields.tagIds,
    };

    if (fields.kind === "transfer") {
        if (fields.toAccountId === "") {
            return {
                ok: false,
                message: "Choose the account the money goes to.",
                field: "toAccount",
            };
        }

        if (fields.toAccountId === fields.accountId) {
            return {
                ok: false,
                message: "A transfer needs two different accounts.",
                field: "toAccount",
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
