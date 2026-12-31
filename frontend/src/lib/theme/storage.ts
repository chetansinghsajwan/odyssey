import type { ThemeStorage } from "@odyssey/mochi/theme/storage.ts";
import { log } from "../log/current";

/** The key the choice is stored under. */
const choiceKey = "odyssey.theme";

/**
 * Stores the choice in the browser's localStorage. When storage is blocked the theme still works
 * for the visit but is forgotten afterwards, so each failure is logged.
 */
export const browserThemeStorage: ThemeStorage = {
    load() {
        try {
            return localStorage.getItem(choiceKey);
        } catch (error) {
            log.warn("could not read the theme choice", error);
            return null;
        }
    },

    save(themeId) {
        try {
            localStorage.setItem(choiceKey, themeId);
        } catch (error) {
            log.warn("could not store the theme choice", error);
        }
    },

    clear() {
        try {
            localStorage.removeItem(choiceKey);
        } catch (error) {
            log.warn("could not remove the theme choice", error);
        }
    },
};
