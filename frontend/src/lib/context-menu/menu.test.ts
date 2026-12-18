import { describe, expect, test } from "vitest";
import { ContextMenu } from "./menu.svelte";

describe("ContextMenu", () => {
    test("opens at the pointer with the items and closes empty", () => {
        const menu = new ContextMenu();
        const items = [{ type: "separator" as const }];

        menu.show(10, 20, items);

        expect(menu.isOpen).toBe(true);
        expect([menu.x, menu.y]).toEqual([10, 20]);
        expect(menu.items).toBe(items);

        menu.close();

        expect(menu.isOpen).toBe(false);
        expect(menu.items).toEqual([]);
    });

    test("a second show replaces the first menu", () => {
        const menu = new ContextMenu();

        menu.show(1, 1, [{ type: "heading", label: "A" }]);
        menu.show(5, 6, [{ type: "heading", label: "B" }]);

        expect([menu.x, menu.y]).toEqual([5, 6]);
        expect(menu.items).toEqual([{ type: "heading", label: "B" }]);
    });
});
