import { describe, expect, it } from "vitest";
import { pressScale } from "./press.ts";

describe("pressScale", () => {
    it("swells a small icon button the most, up to 1.25", () => {
        expect(pressScale(52, 52)).toBe(1.25);
        expect(pressScale(20, 20)).toBe(1.25);
    });

    it("swells a wide button only a little", () => {
        expect(pressScale(130, 40)).toBeCloseTo(1.1);
        expect(pressScale(520, 44)).toBeCloseTo(1.025);
    });

    it("stays finite for an element with no size", () => {
        expect(pressScale(0, 0)).toBe(1.25);
    });
});
