import { describe, expect, test } from "vitest";
import { type DropElement, dropTargetAt } from "./drop";

/** An element with the given data attributes, whose top edge is at `top` pixels. */
function element(dataset: Record<string, string>, top = 0): DropElement {
    return { dataset, getBoundingClientRect: () => ({ top }) };
}

describe("dropTargetAt", () => {
    test("a month day gives the date only", () => {
        expect(
            dropTargetAt([element({ dropDate: "2026-12-16" })], 200, 0),
        ).toEqual({ date: "2026-12-16", minute: null });
    });

    test("a time column gives the minute under the pointer, snapped", () => {
        // The column starts at 100px and an hour is 48px: 196px down is 2 hours.
        expect(
            dropTargetAt(
                [element({ dropDate: "2026-12-16", hourHeight: "48" }, 100)],
                196,
                0,
            ),
        ).toEqual({ date: "2026-12-16", minute: 120 });
    });

    test("takes off where in the chip it was grabbed", () => {
        expect(
            dropTargetAt(
                [element({ dropDate: "2026-12-16", hourHeight: "48" }, 0)],
                48 * 3,
                30,
            ),
        ).toEqual({ date: "2026-12-16", minute: 150 });
    });

    test("skips elements that are not drop zones and takes the topmost zone", () => {
        expect(
            dropTargetAt(
                [
                    element({}),
                    element({ dropDate: "2026-12-17" }),
                    element({ dropDate: "2026-12-18" }),
                ],
                0,
                0,
            )?.date,
        ).toBe("2026-12-17");
    });

    test("finds nothing outside the zones or on a bad date", () => {
        expect(dropTargetAt([], 0, 0)).toBeNull();
        expect(dropTargetAt([element({ dropDate: "soon" })], 0, 0)).toBeNull();
    });
});
