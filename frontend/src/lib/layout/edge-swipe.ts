/** How close to the left edge of the screen a swipe must start, in pixels. */
export const edgeWidth = 24;

/** How far right a swipe must travel, in pixels. */
export const minDistance = 56;

type Point = { x: number; y: number };

/** True for a swipe that starts at the left edge and moves right, more across than down. */
export function isEdgeSwipe(start: Point, end: Point): boolean {
    const across = end.x - start.x;
    const down = Math.abs(end.y - start.y);
    return start.x <= edgeWidth && across >= minDistance && across > down * 2;
}

/** Calls `onSwipe` when a finger swipes in from the left edge. Returns a function that stops listening. */
export function watchEdgeSwipe(onSwipe: () => void): () => void {
    let start: Point | undefined;

    const begin = (event: TouchEvent) => {
        const touch = event.touches[0];
        start =
            event.touches.length === 1 && touch
                ? { x: touch.clientX, y: touch.clientY }
                : undefined;
    };
    const finish = (event: TouchEvent) => {
        const touch = event.changedTouches[0];
        if (
            start &&
            touch &&
            isEdgeSwipe(start, { x: touch.clientX, y: touch.clientY })
        )
            onSwipe();
        start = undefined;
    };
    const cancel = () => (start = undefined);

    window.addEventListener("touchstart", begin, { passive: true });
    window.addEventListener("touchend", finish, { passive: true });
    window.addEventListener("touchcancel", cancel, { passive: true });
    return () => {
        window.removeEventListener("touchstart", begin);
        window.removeEventListener("touchend", finish);
        window.removeEventListener("touchcancel", cancel);
    };
}
