import { isIsoDate } from "@odyssey/mochi/dates.ts";
import { hourHeight, minuteAtOffset, snapMinute } from "./layout";
import type { DropTarget } from "./reschedule";

/** The part of a page element the drop lookup reads, so a test can pass a plain object. */
export type DropElement = {
    dataset: Record<string, string | undefined>;
    getBoundingClientRect(): { top: number };
};

/**
 * Finds where a drag would drop, from the elements under the pointer, topmost first. A drop zone
 * is an element with `data-drop-date`. A time column also has `data-hour-height`, and there the
 * pointer's height gives the minute the task starts at, less where in the chip it was grabbed,
 * snapped to a slot. Any other zone, such as a month day or the all-day strip, gives the date only.
 */
export function dropTargetAt(
    elements: DropElement[],
    pointerY: number,
    grabbedMinutes: number,
): DropTarget | null {
    for (const element of elements) {
        const date = element.dataset.dropDate;

        if (date === undefined || !isIsoDate(date)) {
            continue;
        }

        if (element.dataset.hourHeight === undefined) {
            return { date, minute: null };
        }

        const height = Number(element.dataset.hourHeight) || hourHeight;
        const offset = pointerY - element.getBoundingClientRect().top;

        return {
            date,
            minute: snapMinute(minuteAtOffset(offset, height) - grabbedMinutes),
        };
    }

    return null;
}
