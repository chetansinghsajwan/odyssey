import { log } from "../log/current";
/** Keeps the session token between visits, so a signed-in user stays signed in. */
export interface TokenStorage {
    /** Returns the stored token, or null when there is none. */
    load(): string | null;

    /** Stores the token. */
    save(token: string): void;

    /** Removes the stored token. */
    clear(): void;
}

/** The key the token is stored under. */
const tokenKey = "odyssey.session-token";

/**
 * Stores the token in the browser's localStorage. The same code runs in the Tauri apps, where the
 * webview has its own localStorage. When storage is blocked the app still works for the visit but
 * forgets the user afterwards, so each failure is logged.
 */
export const browserTokenStorage: TokenStorage = {
    load() {
        try {
            return localStorage.getItem(tokenKey);
        } catch (error) {
            log.warn("could not read the session token", error);
            return null;
        }
    },

    save(token) {
        try {
            localStorage.setItem(tokenKey, token);
        } catch (error) {
            log.warn("could not store the session token", error);
        }
    },

    clear() {
        try {
            localStorage.removeItem(tokenKey);
        } catch (error) {
            log.warn("could not remove the session token", error);
        }
    },
};
