import { describe, expect, test } from "vitest";
import { nextScrollHide } from "./scroll-hide.ts";

describe("nextScrollHide", () => {
    test("hides after a scroll down", () => {
        expect(nextScrollHide({ anchor: 100, isHidden: false }, 140)).toEqual({
            anchor: 140,
            isHidden: true,
        });
    });

    test("shows after a scroll up", () => {
        expect(nextScrollHide({ anchor: 300, isHidden: true }, 260)).toEqual({
            anchor: 260,
            isHidden: false,
        });
    });

    test("ignores a small move", () => {
        const state = { anchor: 200, isHidden: true };
        expect(nextScrollHide(state, 195)).toBe(state);
    });

    test("always shows near the top", () => {
        expect(nextScrollHide({ anchor: 40, isHidden: true }, 10)).toEqual({
            anchor: 10,
            isHidden: false,
        });
    });
});
