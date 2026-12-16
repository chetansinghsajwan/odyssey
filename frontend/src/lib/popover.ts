/** The space kept between a popover and the anchor it opens from, and from the window's edge, in pixels. */
const gap = 4;
const edge = 8;

/**
 * Places an open popover under its anchor, or above it when there is more room there. A popover is
 * drawn above everything else, so it is placed with window coordinates and no dialog or scrolling
 * panel can cut it off. Call it right after the popover opens.
 */
export function placePopover(popover: HTMLElement, anchor: HTMLElement): void {
    const box = anchor.getBoundingClientRect();

    popover.style.minWidth = `${box.width}px`;
    popover.style.maxHeight = "none";

    const below = window.innerHeight - box.bottom - gap - edge;
    const above = box.top - gap - edge;
    const opensAbove = popover.offsetHeight > below && above > below;

    popover.style.maxHeight = `${Math.max(120, opensAbove ? above : below)}px`;

    const top = opensAbove
        ? box.top - gap - popover.offsetHeight
        : box.bottom + gap;
    const left = Math.min(
        box.left,
        window.innerWidth - popover.offsetWidth - edge,
    );

    popover.style.top = `${Math.max(edge, top)}px`;
    popover.style.left = `${Math.max(edge, left)}px`;
}
