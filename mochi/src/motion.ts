import { expoInOut } from "svelte/easing";
import { fade, fly, slide } from "svelte/transition";

/** True when the person asked their device for less motion. */
export function prefersReducedMotion(): boolean {
    return (
        typeof window !== "undefined" &&
        window.matchMedia("(prefers-reduced-motion: reduce)").matches
    );
}

/** A duration in milliseconds, or 0 for people who asked for less motion. */
export function ms(duration: number): number {
    return prefersReducedMotion() ? 0 : duration;
}

/** How long a panel, dialog or list change takes. Short, so the screen never feels slow. */
export const quick = 160;

/** A panel or sheet that slides in from the right edge and fades out. */
export function panel(
    node: Element,
    { distance = 16 }: { distance?: number } = {},
) {
    return fly(node, {
        x: distance,
        duration: ms(quick + 20),
        easing: expoInOut,
    });
}

/** A new item that fades in, such as a comment that was just posted. */
export function arrive(node: Element) {
    return fly(node, { y: 6, duration: ms(quick), easing: expoInOut });
}

/** A section that opens and closes in place. */
export function collapse(node: Element) {
    return slide(node, { duration: ms(quick), easing: expoInOut });
}

/** A page, section or calendar period that fades in. It eases in and out. */
export function period(node: Element) {
    return fade(node, { duration: ms(quick), easing: expoInOut });
}

/**
 * A page that slides sideways as it fades, such as one whose tab sits to the side of the last one.
 * A positive `x` comes in from the right or leaves to the right. With `x` at 0 it only fades. It
 * moves the page with `left`, not a transform, because a transform would carry the page's fixed
 * bars along with it. The page must be positioned, such as `position: relative`.
 */
export function shift(_node: Element, { x }: { x: number }) {
    return {
        duration: ms(quick + 60),
        easing: expoInOut,
        css: (t: number, u: number) => `opacity: ${t}; left: ${u * x}px;`,
    };
}

/** The page or section that is replaced fades out as the next one fades in. */
export function leave(node: Element) {
    return fade(node, { duration: ms(quick), easing: expoInOut });
}

/**
 * An underdamped spring from rest, the same one as the `--bounce` token: it overshoots by about
 * 43%, dips under and settles at 1. The progress `t` runs from 0 to 1.
 */
export function spring(t: number): number {
    const damping = 0.26;
    const stiffness = 17;
    const ringing = stiffness * Math.sqrt(1 - damping * damping);
    const decay = Math.exp(-damping * stiffness * t);

    return (
        1 -
        decay *
            (Math.cos(ringing * t) +
                ((damping * stiffness) / ringing) * Math.sin(ringing * t))
    );
}

/**
 * Grows an element out of another one's box, such as a search field out of its search button, by
 * clipping it to that box at the start. It springs open and eases shut. The first child, such as
 * the field's icon, slides from the box's middle to its own place.
 */
export function expandFrom(
    node: HTMLElement,
    {
        from,
        opening = true,
    }: { from: () => Element | null | undefined; opening?: boolean },
) {
    const origin = from()?.getBoundingClientRect();
    const box = node.getBoundingClientRect();
    const icon = node.firstElementChild?.getBoundingClientRect();

    if (!origin) {
        return { duration: 0 };
    }

    const left = origin.left - box.left;
    const right = box.right - origin.right;
    const top = origin.top - box.top;
    const bottom = box.bottom - origin.bottom;
    const shift = icon
        ? origin.left + origin.width / 2 - (icon.left + icon.width / 2)
        : 0;

    return {
        duration: ms(opening ? 600 : 250),
        easing: opening ? spring : expoInOut,
        css: (_t: number, u: number) => `
            clip-path: inset(${top * u}px ${right * u}px ${bottom * u}px ${left * u}px round 999px);
            --shift: ${shift * u}px;
        `,
    };
}
