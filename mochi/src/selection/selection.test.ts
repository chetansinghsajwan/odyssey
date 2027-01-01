import { describe, expect, test } from "vitest";
import { Selection } from "./selection.svelte.ts";
import { rangeBetween } from "./selection.ts";

const order = ["a", "b", "c", "d", "e"];
const plain = { shiftKey: false, ctrlKey: false, metaKey: false };

describe("rangeBetween", () => {
    test("includes both ends in list order, whichever comes first", () => {
        expect(rangeBetween(order, "b", "d")).toEqual(["b", "c", "d"]);
        expect(rangeBetween(order, "d", "b")).toEqual(["b", "c", "d"]);
    });

    test("is empty when an id is not in the list", () => {
        expect(rangeBetween(order, "a", "z")).toEqual([]);
    });
});

describe("Selection", () => {
    test("ignores a plain click while nothing is picked", () => {
        const selection = new Selection();

        expect(selection.click(plain, "a", order)).toBe(false);
        expect(selection.size).toBe(0);
    });

    test("toggles with Ctrl or Cmd, and then with plain clicks", () => {
        const selection = new Selection();

        expect(selection.click({ ...plain, ctrlKey: true }, "a", order)).toBe(
            true,
        );
        expect(selection.click(plain, "c", order)).toBe(true);
        expect(selection.ids).toEqual(["a", "c"]);

        selection.click({ ...plain, metaKey: true }, "a", order);
        expect(selection.ids).toEqual(["c"]);
    });

    test("extends from the anchor with shift and keeps earlier picks", () => {
        const selection = new Selection();

        selection.click({ ...plain, ctrlKey: true }, "e", order);
        selection.click({ ...plain, ctrlKey: true }, "b", order);
        selection.click({ ...plain, shiftKey: true }, "d", order);

        expect(selection.ids.toSorted()).toEqual(["b", "c", "d", "e"]);
    });

    test("starts a shift range at the clicked item when nothing is picked", () => {
        const selection = new Selection();

        selection.click({ ...plain, shiftKey: true }, "c", order);

        expect(selection.ids).toEqual(["c"]);
    });

    test("lets go of items that left the list, and of everything on clear", () => {
        const selection = new Selection();

        selection.click({ ...plain, ctrlKey: true }, "a", order);
        selection.click(plain, "b", order);
        selection.keep(["b", "c"]);
        expect(selection.ids).toEqual(["b"]);

        selection.clear();
        expect(selection.size).toBe(0);
    });
});
