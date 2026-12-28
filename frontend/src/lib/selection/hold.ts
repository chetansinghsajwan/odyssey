/** How long a finger must rest on an item before the hold counts, in milliseconds. */
const holdMs = 450;

/** How far a finger may drift, in pixels, before the touch counts as a scroll, not a hold. */
const driftPx = 10;

/**
 * A Svelte action that calls `onhold` when a finger rests on the element, which is how a touch
 * screen picks an item for a bulk edit. A mouse is ignored, because it has Ctrl and shift-click.
 * A hold that fires swallows the click and the context menu that follow it, so releasing the
 * finger neither opens the item nor shows the right-click menu.
 */
export function hold(node: HTMLElement, onhold: () => void) {
    let current = onhold;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let startX = 0;
    let startY = 0;

    function cancel() {
        clearTimeout(timer);
        timer = undefined;
    }

    function swallowNext(type: "click" | "contextmenu") {
        const stop = (event: Event) => {
            event.preventDefault();
            event.stopPropagation();
        };

        node.addEventListener(type, stop, { capture: true, once: true });
        // shortcut: a swallowed event that never comes is dropped after 600ms, so it cannot eat a later tap.
        setTimeout(
            () => node.removeEventListener(type, stop, { capture: true }),
            600,
        );
    }

    function onPointerDown(event: PointerEvent) {
        if (event.pointerType === "mouse" || !event.isPrimary) {
            return;
        }

        startX = event.clientX;
        startY = event.clientY;
        cancel();
        timer = setTimeout(() => {
            timer = undefined;
            swallowNext("click");
            swallowNext("contextmenu");
            navigator.vibrate?.(10);
            current();
        }, holdMs);
    }

    function onPointerMove(event: PointerEvent) {
        if (
            timer !== undefined &&
            Math.hypot(event.clientX - startX, event.clientY - startY) > driftPx
        ) {
            cancel();
        }
    }

    node.addEventListener("pointerdown", onPointerDown);
    node.addEventListener("pointermove", onPointerMove);
    node.addEventListener("pointerup", cancel);
    node.addEventListener("pointercancel", cancel);

    return {
        update(next: () => void) {
            current = next;
        },
        destroy() {
            cancel();
            node.removeEventListener("pointerdown", onPointerDown);
            node.removeEventListener("pointermove", onPointerMove);
            node.removeEventListener("pointerup", cancel);
            node.removeEventListener("pointercancel", cancel);
        },
    };
}
