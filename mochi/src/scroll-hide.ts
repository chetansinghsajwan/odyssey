/** How far a scroll must travel in one direction before the bars react, in pixels. */
export const minTravel = 12;

/** How close to the top the bars always show, in pixels. */
export const topZone = 16;

/** Where a scroll box was when the bars last reacted, and whether they are hidden. */
export type ScrollHideState = { anchor: number; isHidden: boolean };

/**
 * Returns the next state for a scroll box that is now `top` pixels down. Scrolling down far enough
 * hides the bars, scrolling up far enough shows them, and near the top they always show. Small
 * moves, such as a finger's jitter, change nothing.
 */
export function nextScrollHide(
    state: ScrollHideState,
    top: number,
): ScrollHideState {
    if (top <= topZone) return { anchor: top, isHidden: false };

    const travel = top - state.anchor;
    if (Math.abs(travel) < minTravel) return state;

    return { anchor: top, isHidden: travel > 0 };
}

/**
 * Calls `onChange` when the bars should hide or show, as the page or any box in it scrolls up or
 * down. Each box keeps its own anchor, so a column's scroll does not fight the page's. Returns a
 * function that stops listening.
 */
export function watchScrollHide(
    onChange: (isHidden: boolean) => void,
): () => void {
    const states = new WeakMap<object, ScrollHideState>();
    let isHidden = false;

    const onScroll = (event: Event) => {
        const box =
            event.target instanceof Element
                ? event.target
                : document.scrollingElement;
        if (!box) return;

        // A box's first event already carries its new place, so its anchor starts at the top.
        const previous = states.get(box) ?? { anchor: 0, isHidden };
        const next = nextScrollHide(previous, box.scrollTop);
        states.set(box, next);

        if (next !== previous && next.isHidden !== isHidden) {
            isHidden = next.isHidden;
            onChange(isHidden);
        }
    };

    // Scroll events do not bubble, so a listener in the capture phase hears every box.
    document.addEventListener("scroll", onScroll, {
        capture: true,
        passive: true,
    });
    return () =>
        document.removeEventListener("scroll", onScroll, { capture: true });
}
