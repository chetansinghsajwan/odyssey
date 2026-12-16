import { cubicOut } from "svelte/easing";
import { fade, fly, scale, slide } from "svelte/transition";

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
        easing: cubicOut,
    });
}

/** A dialog that grows a little from its centre while it fades. */
export function dialog(node: Element) {
    return scale(node, { start: 0.97, duration: ms(quick), easing: cubicOut });
}

/** The dim layer behind a dialog. */
export function backdrop(node: Element) {
    return fade(node, { duration: ms(quick), easing: cubicOut });
}

/** A new item that fades in, such as a comment that was just posted. */
export function arrive(node: Element) {
    return fly(node, { y: 6, duration: ms(quick), easing: cubicOut });
}

/** A section that opens and closes in place. */
export function collapse(node: Element) {
    return slide(node, { duration: ms(quick), easing: cubicOut });
}

/** A page, section or calendar period that fades in. It eases out, so it settles gently. */
export function period(node: Element) {
    return fade(node, { duration: ms(quick), easing: cubicOut });
}

/** The page or section that is replaced fades out as the next one fades in. */
export function leave(node: Element) {
    return fade(node, { duration: ms(quick), easing: cubicOut });
}
