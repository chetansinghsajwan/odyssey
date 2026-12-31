import { prefersReducedMotion } from "./motion.ts";

/** The shortest time a press shows, so even the quickest tap gets the whole swell and wobble. */
export const minPress = 100;

/** How far a pressed button's longer side grows, in px, so small and wide buttons swell alike. */
const growth = 13;

/** The scale a pressed button swells to: most for a small icon button, little for a wide one. */
export function pressScale(width: number, height: number): number {
    return 1 + Math.min(0.25, growth / Math.max(width, height, 1));
}

/** The scale an element shows now, mid-animation included. */
function scaleOf(node: Element): string {
    const scale = getComputedStyle(node).scale;
    return scale === "none" || scale === "" ? "1" : scale;
}

/**
 * Makes every button on the page swell the moment a pointer goes down on it and wobble back when it
 * lifts, like a drop of liquid. It listens once on the document, so plain buttons get it too, and it
 * animates `scale`, which no component's own transform or transition touches. A button also gets the
 * `pressed` class while held, since `:active` comes late on touch screens. It returns a cleanup.
 */
export function wobblePresses(root: Document = document): () => void {
    if (prefersReducedMotion()) {
        return () => {};
    }

    const running = new WeakMap<Element, Animation>();

    function animate(
        button: HTMLElement,
        to: string,
        duration: number,
        fill: FillMode,
    ) {
        const from = scaleOf(button);
        running.get(button)?.cancel();
        const tokens = getComputedStyle(root.documentElement);
        const animation = button.animate(
            { scale: [from, to] },
            {
                duration,
                easing:
                    tokens.getPropertyValue("--bounce").trim() || "ease-out",
                fill,
            },
        );
        running.set(button, animation);
    }

    function duration(name: string): number {
        return (
            Number.parseFloat(
                getComputedStyle(root.documentElement).getPropertyValue(name),
            ) || 0
        );
    }

    function down(event: PointerEvent) {
        const button = (event.target as Element | null)?.closest?.(
            "button, [role='button']",
        );
        if (
            !(button instanceof HTMLElement) ||
            button.matches(":disabled, [aria-disabled='true']")
        ) {
            return;
        }

        const downAt = performance.now();
        button.classList.add("pressed");
        animate(
            button,
            String(pressScale(button.offsetWidth, button.offsetHeight)),
            duration("--swell"),
            "forwards",
        );

        function release() {
            window.removeEventListener("pointerup", release);
            window.removeEventListener("pointercancel", release);
            setTimeout(
                () => {
                    button?.classList.remove("pressed");
                    if (button instanceof HTMLElement) {
                        animate(button, "1", duration("--spring"), "none");
                    }
                },
                Math.max(0, minPress - (performance.now() - downAt)),
            );
        }

        window.addEventListener("pointerup", release);
        window.addEventListener("pointercancel", release);
    }

    root.addEventListener("pointerdown", down);
    return () => root.removeEventListener("pointerdown", down);
}
