import { afterEach, describe, expect, it, vi } from "vitest";
import { ms, quick } from "./motion.ts";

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
