import { rangeBetween } from "./selection.ts";

/** The modifier keys of a click, which decide how it changes the selection. */
export type ClickKeys = {
    shiftKey: boolean;
    ctrlKey: boolean;
    metaKey: boolean;
};

/**
 * The items picked for a bulk edit. A list calls `click` for every click on a row: when it answers
 * true the click changed the selection and the row must not open.
 */
export class Selection {
    /** The picked ids, in the order they were picked. */
    ids = $state<string[]>([]);

    /** The item a shift-click extends from: the last one picked on its own. */
    #anchor: string | null = null;

    /** How many items are picked. */
    get size(): number {
        return this.ids.length;
    }

    /** True when the item is picked. */
    has(id: string): boolean {
        return this.ids.includes(id);
    }

    /** Picks an item, or lets it go when it is picked. */
    toggle(id: string): void {
        this.ids = this.has(id)
            ? this.ids.filter((other) => other !== id)
            : [...this.ids, id];
        this.#anchor = id;
    }

    /** Picks every item from the anchor to this one, keeping what was picked before. */
    extend(id: string, ordered: readonly string[]): void {
        const range = rangeBetween(ordered, this.#anchor ?? id, id);

        this.ids = [...new Set([...this.ids, ...range])];
        this.#anchor ??= id;
    }

    /** Lets every item go. */
    clear(): void {
        this.ids = [];
        this.#anchor = null;
    }

    /** Lets go of the items that are not in the list any more, such as deleted ones. */
    keep(present: Iterable<string>): void {
        const valid = new Set(present);
        const kept = this.ids.filter((id) => valid.has(id));

        if (kept.length !== this.ids.length) {
            this.ids = kept;
        }
    }

    /**
     * Handles a click on an item. Shift extends from the anchor, Ctrl or Cmd toggles the item, and a
     * plain click toggles it only while something is picked. It returns true when it did one of these.
     */
    click(keys: ClickKeys, id: string, ordered: readonly string[]): boolean {
        if (keys.shiftKey) {
            this.extend(id, ordered);

            return true;
        }

        if (keys.ctrlKey || keys.metaKey || this.size > 0) {
            this.toggle(id);

            return true;
        }

        return false;
    }
}
