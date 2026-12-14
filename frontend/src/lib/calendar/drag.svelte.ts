import type { DropTarget } from "./reschedule";

/**
 * The drag of a task chip that is under way, shared so the days can mark where it would land.
 * The chip itself follows the pointer; this holds only what the rest of the page needs to see.
 */
class ChipDrag {
    /** The key of the chip being dragged, or null when none is. */
    key = $state<string | null>(null);

    /** Where the chip would land if it were dropped now, or null over no day. */
    target = $state<DropTarget | null>(null);

    /** Starts a drag. */
    begin(key: string): void {
        this.key = key;
        this.target = null;
    }

    /** Ends the drag, dropped or not. */
    end(): void {
        this.key = null;
        this.target = null;
    }
}

/** The app's one chip drag. */
export const chipDrag = new ChipDrag();
