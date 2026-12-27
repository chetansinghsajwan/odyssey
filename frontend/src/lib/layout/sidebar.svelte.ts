import type { SidebarStorage } from "./sidebar-storage.ts";

/** Whether the sidebar is shown on a wide screen. The sidebar and the shell read it. */
export class SidebarState {
    /** True when the sidebar is shown. It starts open. */
    isOpen = $state(true);

    /** True while the sidebar drawer is open on a phone. It is never stored. */
    isDrawerOpen = $state(false);

    /** Where the choice is kept between visits. */
    readonly #storage: SidebarStorage;

    /** Creates the state from the stored choice. Anything but "closed" leaves it open. */
    constructor(storage: SidebarStorage) {
        this.#storage = storage;
        this.isOpen = storage.load() !== "closed";
    }

    /** Opens or closes the drawer that holds the sidebar on a phone. */
    setDrawer(isOpen: boolean): void {
        this.isDrawerOpen = isOpen;
    }

    /** Shows the sidebar when it is hidden and hides it when it is shown, and remembers the choice. */
    toggle(): void {
        this.isOpen = !this.isOpen;
        this.#storage.save(this.isOpen);
    }
}
