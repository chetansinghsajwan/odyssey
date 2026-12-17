import { log } from "../log/current";
/** Keeps whether the sidebar is shown between visits. */
export interface SidebarStorage {
    /** Returns "open" or "closed", or null when nothing is stored. */
    load(): string | null;

    /** Stores whether the sidebar is shown. */
    save(isOpen: boolean): void;
}

/** The key the choice is stored under. */
const sidebarKey = "odyssey.sidebar";

/**
 * Stores the choice in the browser's localStorage. When storage is blocked the choice still works
 * for the visit but is forgotten afterwards, so each failure is logged.
 */
export const browserSidebarStorage: SidebarStorage = {
    load() {
        try {
            return localStorage.getItem(sidebarKey);
        } catch (error) {
            log.warn("could not read the sidebar choice", error);
            return null;
        }
    },

    save(isOpen) {
        try {
            localStorage.setItem(sidebarKey, isOpen ? "open" : "closed");
        } catch (error) {
            log.warn("could not store the sidebar choice", error);
        }
    },
};
