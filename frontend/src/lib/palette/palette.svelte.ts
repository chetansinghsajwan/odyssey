/** Whether the command palette is open. It is state of its own, so a key anywhere can toggle it. */
class Palette {
    /** True while the palette is showing. */
    isOpen = $state(false);

    /** Shows the palette, or hides it when it shows. */
    toggle(): void {
        this.isOpen = !this.isOpen;
    }

    /** Hides the palette. */
    close(): void {
        this.isOpen = false;
    }
}

/** The app's one command palette state. */
export const palette = new Palette();
