import { popups } from "./current";

/**
 * A Svelte action for the scrim of a popup. It moves the scrim to the end of the page, out of the
 * app's shell, because the shell steps back while a popup is open and a transformed parent would
 * pin the popup to itself instead of the window. It also counts the popup as open, and as closed
 * as soon as its fade-out starts.
 */
export function popup(node: HTMLElement) {
    let isHeld = true;

    // The shell scales around the middle of what the window shows, not the middle of the page.
    document.documentElement.style.setProperty(
        "--recede-y",
        `${window.scrollY + window.innerHeight / 2}px`,
    );

    document.body.append(node);
    popups.hold();

    function release() {
        if (isHeld) {
            isHeld = false;
            popups.release();
        }
    }

    node.addEventListener("outrostart", release);

    return { destroy: release };
}
