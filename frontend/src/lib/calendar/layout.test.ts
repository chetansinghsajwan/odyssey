import { describe, expect, test } from "vitest";
import {
    foldItems,
    initialScrollMinute,
    minuteAtOffset,
    offsetOfMinute,
    placeBlocks,
    snapMinute,
    weeksOf,
} from "./layout";

const block = (key: string, startMinute: number, endMinute: number) => ({
    key,
    startMinute,
    endMinute,
});

describe("placeBlocks", () => {
    test("a lone block takes the whole width", () => {
        expect(placeBlocks([block("a", 540, 600)])).toEqual([
            { key: "a", top: 540, height: 60, column: 0, columns: 1 },
        ]);
    });

    test("blocks that do not overlap each take the whole width", () => {
        const placed = placeBlocks([
            block("a", 540, 600),
            block("b", 600, 660),
        ]);

        expect(placed.map((item) => item.columns)).toEqual([1, 1]);
    });

    test("overlapping blocks share the width", () => {
        const placed = placeBlocks([
            block("a", 540, 660),
            block("b", 600, 720),
        ]);

        expect(placed).toMatchObject([
            { key: "a", column: 0, columns: 2 },
            { key: "b", column: 1, columns: 2 },
        ]);
    });

    test("a free column is reused inside a group", () => {
        // a overlaps b and c, but b and c do not overlap each other.
        const placed = placeBlocks([
            block("a", 540, 720),
            block("b", 540, 600),
            block("c", 600, 660),
        ]);
        const byKey = Object.fromEntries(
            placed.map((item) => [item.key, item]),
        );

        expect(byKey.a).toMatchObject({ column: 0, columns: 2 });
        expect(byKey.b).toMatchObject({ column: 1, columns: 2 });
        expect(byKey.c).toMatchObject({ column: 1, columns: 2 });
    });

    test("a later group starts again with one column", () => {
        const placed = placeBlocks([
            block("a", 540, 660),
            block("b", 600, 720),
            block("c", 800, 860),
        ]);

        expect(placed.find((item) => item.key === "c")).toMatchObject({
            column: 0,
            columns: 1,
        });
    });

    test("a very short block is drawn as one slot and overlaps what is in it", () => {
        const placed = placeBlocks([
            block("a", 540, 540),
            block("b", 550, 600),
        ]);

        expect(placed[0].height).toBe(30);
        expect(placed.map((item) => item.columns)).toEqual([2, 2]);
    });

    test("an empty day has nothing placed", () => {
        expect(placeBlocks([])).toEqual([]);
    });
});

describe("month grid helpers", () => {
    test("splits days into weeks", () => {
        const days = Array.from({ length: 14 }, (_, i) => String(i));

        expect(weeksOf(days)).toHaveLength(2);
        expect(weeksOf(days)[1][0]).toBe("7");
    });

    test("folds items past the limit into a count", () => {
        expect(foldItems([1, 2, 3])).toEqual({ shown: [1, 2, 3], hidden: 0 });
        expect(foldItems([1, 2, 3, 4, 5])).toEqual({
            shown: [1, 2, 3],
            hidden: 2,
        });
        expect(foldItems([1, 2], 1)).toEqual({ shown: [1], hidden: 1 });
    });
});

describe("time grid helpers", () => {
    test("snaps to 30 minutes and stays inside the day", () => {
        expect(snapMinute(544)).toBe(540);
        expect(snapMinute(556)).toBe(570);
        expect(snapMinute(-40)).toBe(0);
        expect(snapMinute(1439)).toBe(1410);
    });

    test("converts between minutes and pixels", () => {
        expect(minuteAtOffset(48, 48)).toBe(60);
        expect(offsetOfMinute(90, 48)).toBe(72);
    });

    test("scrolls to an hour before the first block, or the morning", () => {
        expect(initialScrollMinute([])).toBe(480);
        expect(initialScrollMinute([block("a", 600, 660)])).toBe(540);
        expect(initialScrollMinute([block("a", 30, 60)])).toBe(0);
    });
});
