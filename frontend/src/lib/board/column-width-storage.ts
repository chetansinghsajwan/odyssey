import type { ColumnWidthStorage } from "@odyssey/mochi/board/column-width-storage.ts";
import { log } from "../log/current";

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
