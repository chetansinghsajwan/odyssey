import { describe, expect, test } from "vitest";
import {
    bandCenter,
    columnHeight,
    labelledIndexes,
    linePoints,
    niceScale,
    percentUp,
} from "./chart-geometry";

describe("niceScale", () => {
    test("rounds the top up to a round gridline value", () => {
        expect(niceScale(0, 355_050).ticks).toEqual([
            0, 100_000, 200_000, 300_000, 400_000,
        ]);
    });

    test("uses lakh sized steps for big amounts", () => {
        const scale = niceScale(0, 24_000_000);

        expect(scale.max).toBe(30_000_000);
        expect(scale.ticks[1]).toBe(10_000_000);
    });

    test("gives an empty chart a usable scale", () => {
        const scale = niceScale(0, 0);

        expect(scale.min).toBe(0);
        expect(scale.max).toBeGreaterThan(0);
    });

    test("includes negative values", () => {
        const scale = niceScale(-300_000, 500_000);

        expect(scale.min).toBeLessThan(0);
        expect(scale.ticks).toContain(0);
    });
});

describe("positions", () => {
    const scale = niceScale(0, 400_000);

    test("places a value as a percent of the plot", () => {
        expect(percentUp(0, scale)).toBe(0);
        expect(percentUp(200_000, scale)).toBe(50);
        expect(columnHeight(scale.max, scale)).toBe(100);
    });

    test("measures a column from zero when the scale goes below it", () => {
        const wide = niceScale(-100_000, 100_000);

        expect(columnHeight(100_000, wide)).toBe(50);
        expect(columnHeight(-5, wide)).toBe(0);
    });

    test("centres bands and line points", () => {
        expect(bandCenter(0, 4)).toBe(12.5);
        expect(linePoints([0, 400_000], scale)).toEqual([
            { x: 25, y: 0 },
            { x: 75, y: 100 },
        ]);
    });

    test("thins the labels of a dense axis", () => {
        expect(labelledIndexes(7, 16)).toEqual([0, 1, 2, 3, 4, 5, 6]);
        expect(labelledIndexes(31, 16)).toHaveLength(16);
        expect(labelledIndexes(31, 16)[1]).toBe(2);
    });
});
