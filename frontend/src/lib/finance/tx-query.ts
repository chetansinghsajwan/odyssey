/**
 * Which transaction dialog or panel is open, kept in the page address so that it can be linked,
 * reloaded and closed with the browser's back button:
 * - `?tx=<id>` shows a transaction in the side panel.
 * - `?tx=<id>&edit` edits it in the dialog.
 * - `?new` creates one in the dialog.
 */
export type TxOpenState =
    | { mode: "none" }
    | { mode: "new" }
    | { mode: "view"; id: string }
    | { mode: "edit"; id: string };

/** The part of `URLSearchParams` that reading needs, which SvelteKit's read-only version has too. */
type ReadableParams = {
    get(name: string): string | null;
    has(name: string): boolean;
};

/** Reads which transaction is open from the query of the page address. */
export function parseTxQuery(params: ReadableParams): TxOpenState {
    const id = params.get("tx");

    if (id) {
        return params.has("edit") ? { mode: "edit", id } : { mode: "view", id };
    }

    return params.has("new") ? { mode: "new" } : { mode: "none" };
}

/** The names of the query parameters this module owns. */
const ownedParams = ["tx", "edit", "new"];

/**
 * Returns the address with the open state set, keeping every other query parameter. The result is
 * a path and query, ready for `goto`.
 */
export function withTxState(
    url: { pathname: string; search: string },
    state: TxOpenState,
): string {
    const params = new URLSearchParams(url.search);

    for (const name of ownedParams) {
        params.delete(name);
    }

    if (state.mode === "new") {
        params.set("new", "");
    }

    if (state.mode === "view" || state.mode === "edit") {
        params.set("tx", state.id);
    }

    if (state.mode === "edit") {
        params.set("edit", "");
    }

    const query = params.toString().replace(/=(?=&|$)/g, "");

    return query === "" ? url.pathname : `${url.pathname}?${query}`;
}
