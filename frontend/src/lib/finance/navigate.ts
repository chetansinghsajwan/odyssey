import { goto } from "$app/navigation";
import { page } from "$app/state";
import { type TxOpenState, withTxState } from "./tx-query";

/**
 * Moves the page address to another open state of the transaction dialog or panel, keeping the
 * scroll position and the focus. A close replaces the history entry, so Back does not reopen what
 * was just closed.
 */
export function showTransaction(
    state: TxOpenState,
    replace = false,
): Promise<void> {
    return goto(withTxState(page.url, state), { replace, reset: false });
}
