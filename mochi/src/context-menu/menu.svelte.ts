import type { MenuItem } from "./items";

/**
 * The one context menu of the app. Anything the user can right-click asks it to show a list of
 * items at the pointer, and the menu component draws it. Only one menu is open at a time.
 */
export class ContextMenu {
    /** Whether the menu is showing. */
    isOpen = $state(false);

    /** The pointer's position in window coordinates, which the menu opens at. */
    x = $state(0);
    y = $state(0);

    /** The items of the open menu. */
    items = $state.raw<MenuItem[]>([]);

    /** Opens the menu at a position with the items, closing any menu that was open. */
    show(x: number, y: number, items: MenuItem[]): void {
        this.x = x;
        this.y = y;
        this.items = items;
        this.isOpen = true;
    }

    /** Closes the menu. */
    close(): void {
        this.isOpen = false;
        this.items = [];
    }
}
