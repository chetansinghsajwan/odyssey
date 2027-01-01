import { describe, expect, it } from "vitest";
import { closesSheet } from "./sheet-drag.ts";

describe("closesSheet", () => {
    it("closes after a drag past a quarter of the sheet", () => {
        expect(closesSheet(120, 400, 0)).toBe(true);
    });

    it("springs back after a short, slow drag", () => {
        expect(closesSheet(60, 400, 0.1)).toBe(false);
    });

    it("closes after a short flick down", () => {
        expect(closesSheet(30, 400, 0.9)).toBe(true);
    });

    it("springs back after a flick up", () => {
        expect(closesSheet(0, 400, 0.9)).toBe(false);
    });
});
