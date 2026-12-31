import { contextMenu } from "./current";
import type { MenuItem } from "./items";

/**
 * A Svelte action that opens the context menu when the user right-clicks the element. It takes a
 * function, not the items, so the items are built when the menu opens and show the latest state.
 * A right-click on a text field keeps the browser's own menu, which has cut, copy and paste.
 */
export function rightClick(node: HTMLElement, getItems: () => MenuItem[]) {
    let current = getItems;

    function onContextMenu(event: MouseEvent) {
        const target = event.target;

        if (
            target instanceof Element &&
            target.closest("input, textarea, [contenteditable]")
        ) {
            return;
        }

        const items = current();

        if (items.length === 0) {
            return;
        }

        event.preventDefault();
        contextMenu.show(event.clientX, event.clientY, items);
    }

    node.addEventListener("contextmenu", onContextMenu);

    return {
        update(next: () => MenuItem[]) {
            current = next;
        },
        destroy() {
            node.removeEventListener("contextmenu", onContextMenu);
        },
    };
}
