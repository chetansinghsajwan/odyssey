import type { SidebarStorage } from "./sidebar-storage.ts";

/** Whether the sidebar is shown on a wide screen. The sidebar and the shell read it. */
export class SidebarState {
    /** True when the sidebar is shown. It starts open. */
    isOpen = $state(true);

    /** Where the choice is kept between visits. */
    readonly #storage: SidebarStorage;

    /** Creates the state from the stored choice. Anything but "closed" leaves it open. */
    constructor(storage: SidebarStorage) {
        this.#storage = storage;
        this.isOpen = storage.load() !== "closed";
    }

    /** Shows the sidebar when it is hidden and hides it when it is shown, and remembers the choice. */
    toggle(): void {
        this.isOpen = !this.isOpen;
        this.#storage.save(this.isOpen);
    }
}
