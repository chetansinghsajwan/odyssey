import { describe, expect, test } from "vitest";
import { pathOf, routeArrow } from "./arrows";

const rowHeight = 34;

/** Builds a bar box on a row. */
function bar(left: number, right: number, row: number) {
    return { left, right, centerY: row * rowHeight + rowHeight / 2 };
}

/** Reports whether every segment is horizontal or vertical. */
function isRightAngled(points: { x: number; y: number }[]): boolean {
    return points.every(
        (point, index) =>
            index === 0 ||
            point.x === points[index - 1].x ||
            point.y === points[index - 1].y,
    );
}

describe("routeArrow", () => {
    const predecessor = bar(100, 200, 0);

    test("finish to start leaves the right edge and enters the left edge", () => {
        const successor = bar(260, 340, 2);
        const points = routeArrow(
            "finish_to_start",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points[0]).toEqual({ x: 200, y: predecessor.centerY });
        expect(points[points.length - 1]).toEqual({
            x: 260,
            y: successor.centerY,
        });
        expect(points[1].x).toBe(230);
        expect(isRightAngled(points)).toBe(true);
        expect(points).toHaveLength(4);
    });

    test("finish to start detours through the row gap when the successor starts too early", () => {
        const successor = bar(150, 300, 1);
        const points = routeArrow(
            "finish_to_start",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points).toHaveLength(6);
        expect(points[0]).toEqual({ x: 200, y: predecessor.centerY });
        expect(points[points.length - 1]).toEqual({
            x: 150,
            y: successor.centerY,
        });
        expect(points[2].y).toBe(predecessor.centerY + rowHeight / 2);
        expect(points[points.length - 2].x).toBe(140);
        expect(isRightAngled(points)).toBe(true);
    });

    test("start to start runs down the left side and enters the left edge", () => {
        const successor = bar(140, 220, 1);
        const points = routeArrow(
            "start_to_start",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points[0]).toEqual({ x: 100, y: predecessor.centerY });
        expect(points[1].x).toBe(90);
        expect(points[points.length - 1].x).toBe(140);
        expect(isRightAngled(points)).toBe(true);
    });

    test("finish to finish runs down the right side and enters the right edge", () => {
        const successor = bar(120, 260, 1);
        const points = routeArrow(
            "finish_to_finish",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points[0]).toEqual({ x: 200, y: predecessor.centerY });
        expect(points[1].x).toBe(270);
        expect(points[points.length - 1]).toEqual({
            x: 260,
            y: successor.centerY,
        });
        expect(isRightAngled(points)).toBe(true);
    });

    test("start to finish leaves the left edge and enters the right edge", () => {
        const successor = bar(0, 50, 3);
        const points = routeArrow(
            "start_to_finish",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points[0]).toEqual({ x: 100, y: predecessor.centerY });
        expect(points[points.length - 1]).toEqual({
            x: 50,
            y: successor.centerY,
        });
        expect(points).toHaveLength(4);
        expect(isRightAngled(points)).toBe(true);
    });

    test("start to finish detours when the successor ends after the predecessor starts", () => {
        const successor = bar(80, 300, 1);
        const points = routeArrow(
            "start_to_finish",
            predecessor,
            successor,
            rowHeight,
        );

        expect(points).toHaveLength(6);
        expect(points[1].x).toBe(90);
        expect(points[points.length - 2].x).toBe(310);
        expect(isRightAngled(points)).toBe(true);
    });

    test("goes up when the successor is above", () => {
        const below = bar(100, 200, 3);
        const above = bar(300, 360, 1);
        const points = routeArrow("finish_to_start", below, above, rowHeight);

        expect(points[points.length - 1].y).toBeLessThan(points[0].y);
    });
});

describe("pathOf", () => {
    test("starts with a move and ends at the last point", () => {
        const path = pathOf([
            { x: 0, y: 0 },
            { x: 20, y: 0 },
            { x: 20, y: 30 },
            { x: 40, y: 30 },
        ]);

        expect(path.startsWith("M0 0")).toBe(true);
        expect(path.endsWith("L40 30")).toBe(true);
        expect(path).toContain("Q20 0");
    });

    test("is empty for no points", () => {
        expect(pathOf([])).toBe("");
    });
});
