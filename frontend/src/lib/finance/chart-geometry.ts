/**
 * The geometry of the charts, as percentages of the plot. The charts are divs and SVG sized by
 * CSS, so every position is a fraction of the plot and nothing needs the width in pixels.
 */

/** The steps a gridline can be spaced by, as multiples of a power of ten rupees. */
const niceSteps = [1, 2, 2.5, 5, 10];

/** The vertical scale of a chart: its range and the values of its gridlines, in minor units. */
export type Scale = {
    min: number;
    max: number;
    ticks: number[];
};

/**
 * Builds a scale that holds the data and zero, with round gridline values such as 0, 1k, 2k. The
 * gridline spacing is the smallest round step that gives at most `tickCount` intervals. All sizes
 * are in minor units, and the step is chosen in rupees, so a tick is always a whole rupee.
 */
export function niceScale(
    minMinor: number,
    maxMinor: number,
    tickCount = 4,
): Scale {
    const low = Math.min(0, minMinor);
    const high = Math.max(0, maxMinor);
    const span = Math.max(high - low, 100);
    const rawStepRupees = span / 100 / tickCount;
    const magnitude = 10 ** Math.floor(Math.log10(rawStepRupees));
    const stepRupees =
        niceSteps
            .map((step) => step * magnitude)
            .find((step) => step >= rawStepRupees) ?? 10 * magnitude;
    const step = Math.max(1, Math.round(stepRupees * 100));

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
