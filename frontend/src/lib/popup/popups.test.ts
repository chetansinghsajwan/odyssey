import { describe, expect, test } from "vitest";
import { Popups } from "./popups.svelte";

describe("Popups", () => {
    test("is open while any popup holds on", () => {
        const popups = new Popups();

        expect(popups.isOpen).toBe(false);

        popups.hold();
        popups.hold();
        popups.release();

        expect(popups.isOpen).toBe(true);

        popups.release();

        expect(popups.isOpen).toBe(false);
    });

    test("never counts below zero", () => {
        const popups = new Popups();

        popups.release();
        popups.hold();

        expect(popups.count).toBe(1);
    });
});
