/**
 * Counts the popups that are open, so the page behind them can step back while any is. A popup
 * holds on when it opens and lets go when it starts to close, so the page returns together with
 * the popup's fade and not after it.
 */
export class Popups {
    /** How many popups are open. */
    count = $state(0);

    /** Whether any popup is open. */
    isOpen = $derived(this.count > 0);

    /** Records that a popup opened. */
    hold(): void {
        this.count++;
    }

    /** Records that a popup started to close. It never goes below zero. */
    release(): void {
        this.count = Math.max(0, this.count - 1);
    }
}
