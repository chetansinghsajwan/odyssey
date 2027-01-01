/**
 * The geometry of the charts, as percentages of the plot. The charts are divs and SVG sized by
 * CSS, so every position is a fraction of the plot and nothing needs the width in pixels.
 */

import type { Band, ColumnMode } from "./types.ts";

/** The steps a gridline can be spaced by, as multiples of a power of ten units. */
const niceSteps = [1, 2, 2.5, 5, 10];

/** The vertical scale of a chart: its range and the values of its gridlines. */
export type Scale = {
    min: number;
    max: number;
    ticks: number[];
};

/**
 * Builds a scale that holds the data and zero, with round gridline values such as 0, 1k, 2k. The
 * gridline spacing is the smallest round step that gives at most `tickCount` intervals. The step is
 * chosen in `unit`s, so money kept in minor units passes 100 to get round rupee steps.
 */
export function niceScale(
    minValue: number,
    maxValue: number,
    tickCount = 4,
    unit = 1,
): Scale {
    const low = Math.min(0, minValue);
    const high = Math.max(0, maxValue);
    const span = Math.max(high - low, unit);
    const rawStepUnits = span / unit / tickCount;
    const magnitude = 10 ** Math.floor(Math.log10(rawStepUnits));
    const stepUnits =
        niceSteps
            .map((step) => step * magnitude)
            .find((step) => step >= rawStepUnits) ?? 10 * magnitude;
    const step = Math.max(1, Math.round(stepUnits * unit));

    const min = Math.floor(low / step) * step;
    const max = Math.max(Math.ceil(high / step) * step, min + step);
    const ticks: number[] = [];

    for (let tick = min; tick <= max; tick += step) {
        ticks.push(tick);
    }

    return { min, max, ticks };
}

/** Returns how far up the plot a value is, from 0 at the bottom to 100 at the top. */
export function percentUp(value: number, scale: Scale): number {
    const span = scale.max - scale.min;

    return span === 0 ? 0 : ((value - scale.min) / span) * 100;
}

/** Returns the height of a column from zero, in percent of the plot. It is never negative. */
export function columnHeight(value: number, scale: Scale): number {
    return Math.max(0, percentUp(value, scale) - percentUp(0, scale));
}

/** Returns the middle of a band, in percent of the plot width, for `count` equal bands. */
export function bandCenter(index: number, count: number): number {
    return ((index + 0.5) / count) * 100;
}

/**
 * Chooses which bands get a label on the horizontal axis, so that 31 days do not crowd. At most
 * `maxLabels` are shown, evenly spaced from the first band.
 */
export function labelledIndexes(count: number, maxLabels: number): number[] {
    const every = Math.max(1, Math.ceil(count / maxLabels));
    const indexes: number[] = [];

    for (let index = 0; index < count; index += every) {
        indexes.push(index);
    }

    return indexes;
}

/** A point on a line chart, in percent of the plot from the left and from the bottom. */
export type LinePoint = { x: number; y: number };

/** Places a series on the plot with one point in the middle of each band. */
export function linePoints(values: number[], scale: Scale): LinePoint[] {
    return values.map((value, index) => ({
        x: bandCenter(index, values.length),
        y: percentUp(value, scale),
    }));
}

/** Returns the largest height the bands reach, for sizing the scale. */
export function bandsMax(bands: Band[], mode: ColumnMode): number {
    return bands.reduce((largest, band) => {
        const values = band.parts.map((part) => part.value);
        const height =
            mode === "stacked"
                ? values.reduce((a, b) => a + b, 0)
                : Math.max(0, ...values);

        return Math.max(largest, height);
    }, 0);
}
