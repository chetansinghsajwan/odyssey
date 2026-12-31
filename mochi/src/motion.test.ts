import { afterEach, describe, expect, it, vi } from "vitest";
import { ms, quick, spring } from "./motion.ts";

function stubReducedMotion(reduced: boolean) {
    vi.stubGlobal("window", { matchMedia: () => ({ matches: reduced }) });
}

describe("ms", () => {
    afterEach(() => {
        vi.unstubAllGlobals();
    });

    it("keeps the duration when motion is allowed", () => {
        stubReducedMotion(false);

        expect(ms(quick)).toBe(quick);
    });

    it("is zero when the person asked for less motion", () => {
        stubReducedMotion(true);

        expect(ms(quick)).toBe(0);
    });

    it("keeps the duration when there is no window", () => {
        expect(ms(quick)).toBe(quick);
    });
});

describe("spring", () => {
    it("starts at rest at 0 and settles at 1", () => {
        expect(spring(0)).toBe(0);
        expect(spring(1)).toBeCloseTo(1, 1);
    });

    it("overshoots past 1 on the way", () => {
        const peak = Math.max(
            ...Array.from({ length: 101 }, (_, step) => spring(step / 100)),
        );

        expect(peak).toBeGreaterThan(1.3);
    });
});
