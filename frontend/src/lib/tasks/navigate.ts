import { goto } from "$app/navigation";
import { page } from "$app/state";
import { type PanelState, withPanel } from "./route";

/** Moves the URL to a panel state on the current page, keeping the other query parameters. */
function showPanel(panel: PanelState): Promise<void> {
    const query = withPanel(page.url.searchParams, panel);

    return goto(`${page.url.pathname}${query}`, {
        reset: false,
    });
}

/** Opens the view panel of a task. */
export function openTask(taskId: string): Promise<void> {
    return showPanel({ kind: "view", taskId });
}

/** Opens the edit form of a task. */
export function editTask(taskId: string): Promise<void> {
    return showPanel({ kind: "edit", taskId });
}

/** Opens the create dialog. */
export function openCreateDialog(): Promise<void> {
    return showPanel({ kind: "new" });
}

/** Closes the panel or the dialog. */
export function closePanel(): Promise<void> {
    return showPanel({ kind: "none" });
}
