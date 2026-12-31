import type { IsoDate } from "@odyssey/mochi/dates.ts";
import { minutesPerDay } from "./time";

/** The minutes in one slot of the time grid. Dragging snaps to it. */
export const slotMinutes = 30;

/** How many chips a month day shows before the rest fold into "+N more". */
export const maxChipsPerDay = 3;

/** The height of an hour in the time grid, in pixels. */
export const hourHeight = 48;

/** A block to place in a day column: a key and the minutes it covers. */
export type TimeBlock = { key: string; startMinute: number; endMinute: number };

/**
 * A block placed in a day column. `column` of `columns` is the side-by-side slot it takes, so
 * blocks that overlap in time share the width. `top` and `height` are in minutes.
 */
export type PlacedBlock = {
    key: string;
    top: number;
    height: number;
    column: number;
    columns: number;
};

/** Returns the minutes a block takes on screen. A very short one is drawn as one slot. */
function displayEnd(block: TimeBlock): number {
    return Math.max(block.endMinute, block.startMinute + slotMinutes);
}

/**
 * Places the blocks of one day side by side. Blocks that overlap, directly or through a chain of
 * others, form a group, and every block in the group gets the same number of columns. A block
 * takes the first column that is free when it starts.
 */
export function placeBlocks(blocks: TimeBlock[]): PlacedBlock[] {
    const sorted = [...blocks].sort(
        (a, b) =>
            a.startMinute - b.startMinute ||
            displayEnd(b) - displayEnd(a) ||
            a.key.localeCompare(b.key),
    );
    const placed: PlacedBlock[] = [];

    let group: PlacedBlock[] = [];
    let columnEnds: number[] = [];
    let groupEnd = -1;

    const closeGroup = () => {
        for (const block of group) {
            block.columns = columnEnds.length;
        }

        group = [];
        columnEnds = [];
    };

    for (const block of sorted) {
        if (block.startMinute >= groupEnd) {
            closeGroup();
            groupEnd = -1;
        }

        let column = columnEnds.findIndex((end) => end <= block.startMinute);
        if (column === -1) {
            column = columnEnds.length;
        }

        columnEnds[column] = displayEnd(block);
        groupEnd = Math.max(groupEnd, displayEnd(block));

        const item: PlacedBlock = {
            key: block.key,
            top: block.startMinute,
            height: displayEnd(block) - block.startMinute,
            column,
            columns: 1,
        };

        group.push(item);
        placed.push(item);
    }

    closeGroup();

    return placed;
}

/** Splits days into weeks of seven, the rows of the month grid. */
export function weeksOf(days: IsoDate[]): IsoDate[][] {
    const weeks: IsoDate[][] = [];

    for (let index = 0; index < days.length; index += 7) {
        weeks.push(days.slice(index, index + 7));
    }

    return weeks;
}

/** Splits a day's items into the ones shown as chips and the count that folds into "+N more". */
export function foldItems<T>(
    items: T[],
    max: number = maxChipsPerDay,
): { shown: T[]; hidden: number } {
    return {
        shown: items.slice(0, max),
        hidden: Math.max(0, items.length - max),
    };
}

/** Rounds minutes to the nearest slot, and keeps a block of its start inside the day. */
export function snapMinute(minute: number, step: number = slotMinutes): number {
    const snapped = Math.round(minute / step) * step;

    return Math.min(minutesPerDay - step, Math.max(0, snapped));
}

/** Returns the minutes after midnight at a distance in pixels from the top of a day column. */
export function minuteAtOffset(
    offset: number,
    height: number = hourHeight,
): number {
    return (offset / height) * 60;
}

/** Returns the pixel distance from the top of a day column of a time of day. */
export function offsetOfMinute(
    minute: number,
    height: number = hourHeight,
): number {
    return (minute / 60) * height;
}

/** The time the grid scrolls to when it has nothing to show: the start of a working morning. */
const defaultScrollMinute = 8 * 60;

/** Returns the time the grid scrolls to: an hour before the first block, or 08:00 with none. */
export function initialScrollMinute(blocks: TimeBlock[]): number {
    if (blocks.length === 0) {
        return defaultScrollMinute;
    }

    const first = Math.min(...blocks.map((block) => block.startMinute));

    return Math.max(0, first - 60);
}
