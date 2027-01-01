import { describe, expect, test } from "vitest";
import { isEdgeSwipe } from "./edge-swipe.ts";

describe("isEdgeSwipe", () => {
    test("accepts a swipe right from the left edge", () => {
        expect(isEdgeSwipe({ x: 5, y: 300 }, { x: 120, y: 310 })).toBe(true);
    });

    test("ignores a swipe that starts away from the edge", () => {
        expect(isEdgeSwipe({ x: 80, y: 300 }, { x: 200, y: 300 })).toBe(false);
    });

    test("ignores a short swipe", () => {
        expect(isEdgeSwipe({ x: 5, y: 300 }, { x: 40, y: 300 })).toBe(false);
    });

    test("ignores a mostly vertical swipe", () => {
        expect(isEdgeSwipe({ x: 5, y: 300 }, { x: 80, y: 500 })).toBe(false);
    });

    test("ignores a swipe to the left", () => {
        expect(isEdgeSwipe({ x: 5, y: 300 }, { x: -50, y: 300 })).toBe(false);
    });
});
