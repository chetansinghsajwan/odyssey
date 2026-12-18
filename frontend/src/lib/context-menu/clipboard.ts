import { log } from "../log/current";

/**
 * Puts text on the clipboard. It logs and reports false when the browser refuses, which happens
 * outside a secure page or when the user denied access, so the caller can tell the user.
 */
export async function copyText(text: string): Promise<boolean> {
    try {
        await navigator.clipboard.writeText(text);

        return true;
    } catch (error) {
        log.warn(`could not copy to the clipboard: ${String(error)}`);

        return false;
    }
}
