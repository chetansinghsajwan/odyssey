import { log } from "../log/current";
/** Keeps the board column width between visits. */
export interface ColumnWidthStorage {
    /** Returns the stored width as text, or null when none is stored. */
    load(): string | null;

    /** Stores a width in rem. */
    save(width: number): void;

    /** Removes the stored width, so the default is used again. */
    clear(): void;
}

/** The key the width is stored under. */
const widthKey = "odyssey.board.column-width";

/**
 * Stores the width in the browser's localStorage. When storage is blocked the width still works
 * for the visit but is forgotten afterwards, so each failure is logged.
 */
export const browserColumnWidthStorage: ColumnWidthStorage = {
    load() {
        try {
            return localStorage.getItem(widthKey);
        } catch (error) {
            log.warn("could not read the column width", error);
            return null;
        }
    },

    save(width) {
        try {
            localStorage.setItem(widthKey, String(width));
        } catch (error) {
            log.warn("could not store the column width", error);
        }
    },

    clear() {
        try {
            localStorage.removeItem(widthKey);
        } catch (error) {
            log.warn("could not remove the column width", error);
        }
    },
};
