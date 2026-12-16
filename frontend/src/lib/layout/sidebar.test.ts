import { describe, expect, test } from "vitest";
import { SidebarState } from "./sidebar.svelte.ts";
import type { SidebarStorage } from "./sidebar-storage.ts";

/** Keeps the choice in memory. */
function memoryStorage(
    stored: string | null = null,
): SidebarStorage & { stored: string | null } {
    const storage = {
        stored,
        load: () => storage.stored,
        save: (isOpen: boolean) => {
            storage.stored = isOpen ? "open" : "closed";
        },
    };

    return storage;
}

describe("SidebarState", () => {
    test("starts open when nothing is stored", () => {
        expect(new SidebarState(memoryStorage()).isOpen).toBe(true);
    });

    test("starts closed when the stored choice is closed", () => {
        expect(new SidebarState(memoryStorage("closed")).isOpen).toBe(false);
    });

    test("ignores a stored value it does not know", () => {
        expect(new SidebarState(memoryStorage("sideways")).isOpen).toBe(true);
    });

    test("toggles and remembers each choice", () => {
        const storage = memoryStorage();
        const state = new SidebarState(storage);

        state.toggle();
        expect(state.isOpen).toBe(false);
        expect(storage.stored).toBe("closed");

        state.toggle();
        expect(state.isOpen).toBe(true);
        expect(storage.stored).toBe("open");
    });
});
