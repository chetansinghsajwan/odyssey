import { describe, expect, test, vi } from "vitest";
import { ColumnWidth } from "./column-width.svelte.ts";
import {
    clampColumnWidth,
    defaultColumnWidth,
    maxColumnWidth,
    minColumnWidth,
    parseColumnWidth,
} from "./column-width.ts";
import type { ColumnWidthStorage } from "./column-width-storage.ts";

/** Keeps the width in memory. */
function memoryStorage(
    stored: string | null = null,
): ColumnWidthStorage & { stored: string | null } {
    const storage = {
        stored,
        load: () => storage.stored,
        save: (width: number) => {
            storage.stored = String(width);
        },
        clear: () => {
            storage.stored = null;
        },
    };

    return storage;
}

describe("clampColumnWidth", () => {
    test("keeps a width inside the range", () => {
        expect(clampColumnWidth(minColumnWidth - 5)).toBe(minColumnWidth);
        expect(clampColumnWidth(maxColumnWidth + 5)).toBe(maxColumnWidth);
        expect(clampColumnWidth(20)).toBe(20);
    });

    test("rounds to a whole step", () => {
        expect(clampColumnWidth(20.4)).toBe(20);
        expect(clampColumnWidth(20.6)).toBe(21);
    });
});

describe("parseColumnWidth", () => {
    test("reads a number in range", () => {
        expect(parseColumnWidth("22")).toBe(22);
    });

    test("rejects nothing stored, text and numbers out of range", () => {
        expect(parseColumnWidth(null)).toBeNull();
        expect(parseColumnWidth("wide")).toBeNull();
        expect(parseColumnWidth("3")).toBeNull();
        expect(parseColumnWidth("500")).toBeNull();
    });
});

describe("ColumnWidth", () => {
    test("starts at the default with nothing stored", () => {
        const width = new ColumnWidth(memoryStorage());

        expect(width.rem).toBe(defaultColumnWidth);
        expect(width.isChanged).toBe(false);
    });

    test("starts from the stored width", () => {
        expect(new ColumnWidth(memoryStorage("24")).rem).toBe(24);
    });

    test("drops a stored width that is not valid, and says so", () => {
        const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
        const storage = memoryStorage("wide");
        const width = new ColumnWidth(storage);

        expect(width.rem).toBe(defaultColumnWidth);
        expect(storage.stored).toBeNull();
        expect(warn).toHaveBeenCalledOnce();

        warn.mockRestore();
    });

    test("keeps a set width in range and stores it", () => {
        const storage = memoryStorage();
        const width = new ColumnWidth(storage);

        width.set(100);

        expect(width.rem).toBe(maxColumnWidth);
        expect(storage.stored).toBe(String(maxColumnWidth));
        expect(width.isChanged).toBe(true);
    });

    test("goes back to the default and forgets the stored width", () => {
        const storage = memoryStorage("24");
        const width = new ColumnWidth(storage);

        width.reset();

        expect(width.rem).toBe(defaultColumnWidth);
        expect(storage.stored).toBeNull();
    });
});
