import type { Finance } from "./finance.svelte";
import type { Transaction, TransactionInput } from "./types";

/** What to do with the receipt when a transaction is saved. */
export type ReceiptChange = {
    /** A new file to upload, or null for none. */
    file: File | null;

    /** True to remove the receipt the transaction already has. It is ignored when a file is set. */
    removeExisting: boolean;
};

/**
 * Which save to make: a new transaction, or a replacement of an existing one. An edit carries the
 * `updatedAt` the user's copy has, so the server can tell when someone else changed it.
 */
export type SaveTarget =
    | { mode: "create" }
    | { mode: "edit"; id: string; updatedAt: string };

/**
 * The result of a save. When the transaction is saved but its receipt is not, `ok` is still true
 * and `notice` says what went wrong, because the transaction exists and must not be saved again.
 */
export type SaveResult =
    | { ok: true; tx: Transaction; notice: string | null }
    | { ok: false; message: string };

/**
 * Saves a transaction and then its receipt. The receipt goes up after the transaction because the
 * server attaches it to an existing transaction. A failed receipt does not undo the transaction:
 * the result carries a notice for the user instead.
 */
export async function saveTransaction(
    finance: Finance,
    target: SaveTarget,
    input: TransactionInput,
    receipt: ReceiptChange,
): Promise<SaveResult> {
    const saved =
        target.mode === "create"
            ? await finance.createTransaction(input)
            : await finance.updateTransaction(target.id, {
                  ...input,
                  expectedUpdatedAt: target.updatedAt,
              });

    if (!saved.ok) {
        return { ok: false, message: saved.message };
    }

    let tx = saved.data;
    let notice: string | null = null;

    if (receipt.file) {
        const uploaded = await finance.attachReceipt(tx.id, receipt.file);

        if (uploaded.ok) {
            tx = uploaded.data;
        } else {
            notice = `The transaction was saved, but the receipt could not be uploaded: ${uploaded.message}`;
        }
    } else if (receipt.removeExisting && tx.receipt) {
        const removed = await finance.removeReceipt(tx.id);

        if (removed.ok) {
            tx = { ...tx, receipt: undefined };
        } else {
            notice = `The transaction was saved, but the receipt could not be removed: ${removed.message}`;
        }
    }

    return { ok: true, tx, notice };
}
