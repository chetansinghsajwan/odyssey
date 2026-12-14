/**
 * Returns the address of the Odyssey REST API. It comes from the VITE_API_URL setting, because the
 * web app and the Tauri apps reach the server at different addresses. Without it the app stops
 * with a message that names the setting, and does not guess an address.
 */
export function apiBaseUrl(): string {
    const url = import.meta.env.VITE_API_URL;

    if (!url) {
        throw new Error(
            "VITE_API_URL is not set: set it to the address of the Odyssey API, for example /api in development.",
        );
    }

    return url;
}
