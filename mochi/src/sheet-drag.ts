import { getContext, setContext } from "svelte";

/** The share of a sheet's height a drag must pass to close it. */
export const closeShare = 0.25;

/** How fast a flick must move down to close a sheet, however short, in pixels per millisecond. */
export const closeSpeed = 0.5;

/** True when a drag down of `distance` pixels at `speed` should close a sheet `height` pixels tall. */
export function closesSheet(
    distance: number,
    height: number,
    speed: number,
): boolean {
    return (
        distance > height * closeShare || (distance > 0 && speed > closeSpeed)
    );
}

const key = Symbol("sheet");

/** Lets a dialog's parts ask it to close, as Escape would. */
export function provideSheetClose(close: () => void): void {
    setContext(key, close);
}

/**
 * Makes `node`, the top of a phone's bottom sheet, drag the sheet down with a finger. A drag past a
 * quarter of the sheet, or a flick, asks the dialog to close; a shorter one springs it back. The
 * owner may keep it open, such as for unsaved changes, and then it springs back too. Presses on
 * buttons and fields stay theirs. Call it while the component starts, inside the dialog.
 */
export function sheetDrag(): (node: HTMLElement) => () => void {
    const close = getContext<(() => void) | undefined>(key);

    return (node) => {
        let sheet: HTMLElement | null = null;
        let startY = 0;
        let lastY = 0;
        let lastTime = 0;
        let speed = 0;

        const springBack = (target: HTMLElement) => {
            target.style.transition = "translate var(--sheet)";
            target.style.translate = "";
        };

        const down = (event: PointerEvent) => {
            const isControl =
                event.target instanceof Element &&
                event.target.closest("button, a, input, select, textarea");
            if (
                !close ||
                isControl ||
                !event.isPrimary ||
                window.matchMedia("(min-width: 48rem)").matches
            )
                return;

            sheet = node.closest<HTMLElement>(".dialog");
            if (!sheet) return;

            node.setPointerCapture(event.pointerId);
            startY = lastY = event.clientY;
            lastTime = event.timeStamp;
            speed = 0;
            sheet.style.transition = "none";
        };

        const move = (event: PointerEvent) => {
            if (!sheet) return;

            const elapsed = event.timeStamp - lastTime;
            if (elapsed > 0) speed = (event.clientY - lastY) / elapsed;
            lastY = event.clientY;
            lastTime = event.timeStamp;
            sheet.style.translate = `0 ${Math.max(0, event.clientY - startY)}px`;
        };

        const up = () => {
            const target = sheet;
            sheet = null;
            if (!target) return;

            if (!closesSheet(lastY - startY, target.offsetHeight, speed)) {
                springBack(target);
                return;
            }

            // The sheet leaves from where the finger let go. If the owner keeps it open, it springs back.
            close?.();
            requestAnimationFrame(() => {
                if (!target.classList.contains("closing")) springBack(target);
            });
        };

        const cancel = () => {
            if (sheet) springBack(sheet);
            sheet = null;
        };

        node.addEventListener("pointerdown", down);
        node.addEventListener("pointermove", move);
        node.addEventListener("pointerup", up);
        node.addEventListener("pointercancel", cancel);
        return () => {
            node.removeEventListener("pointerdown", down);
            node.removeEventListener("pointermove", move);
            node.removeEventListener("pointerup", up);
            node.removeEventListener("pointercancel", cancel);
        };
    };
}
