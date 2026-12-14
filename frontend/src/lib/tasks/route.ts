/**
 * What the task panel or dialog is showing. It lives in the URL query so a refresh, a shared
 * link and the browser's back button all keep it:
 * - `?task=<id>` is the view panel of a task.
 * - `?task=<id>&edit` is its edit form.
 * - `?new` is the create dialog.
 */
export type PanelState =
    | { kind: "none" }
    | { kind: "view"; taskId: string }
    | { kind: "edit"; taskId: string }
    | { kind: "new" };

/** The read side of a URL query, which both `URLSearchParams` and SvelteKit's read-only copy have. */
export type QueryParams = {
    get(name: string): string | null;
    has(name: string): boolean;
    toString(): string;
};

/** The query parameter that holds the ID of the open task. */
const taskParam = "task";

/** The query parameter that switches the open task to its edit form. */
const editParam = "edit";

/** The query parameter that opens the create dialog. */
const newParam = "new";

/** Reads the panel state out of a URL's query. The create dialog wins over a task. */
export function parsePanel(params: QueryParams): PanelState {
    if (params.has(newParam)) {
        return { kind: "new" };
    }

    const taskId = params.get(taskParam);
    if (!taskId) {
        return { kind: "none" };
    }

    return params.has(editParam)
        ? { kind: "edit", taskId }
        : { kind: "view", taskId };
}

/**
 * Returns a query string, with its leading `?` or empty, that holds the given panel state and
 * keeps every other parameter of the current query.
 */
export function withPanel(current: QueryParams, panel: PanelState): string {
    const params = new URLSearchParams(current.toString());

    params.delete(taskParam);
    params.delete(editParam);
    params.delete(newParam);

    if (panel.kind === "new") {
        params.set(newParam, "");
    }

    if (panel.kind === "view" || panel.kind === "edit") {
        params.set(taskParam, panel.taskId);
    }

    if (panel.kind === "edit") {
        params.set(editParam, "");
    }

    // A bare flag reads better as `?new` than as `?new=`.
    const text = params.toString().replace(/=(&|$)/g, "$1");

    return text === "" ? "" : `?${text}`;
}
