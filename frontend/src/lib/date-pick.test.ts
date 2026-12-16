import { describe, expect, test } from "vitest";
import { isWithin, moveFocus } from "./date-pick.ts";

describe("moveFocus", () => {
    test("moves by a day with the left and right arrows", () => {
        expect(moveFocus("2026-12-15", "ArrowLeft")).toBe("2026-12-14");
        expect(moveFocus("2026-12-31", "ArrowRight")).toBe("2027-01-01");
    });

    test("moves by a week with the up and down arrows", () => {
        expect(moveFocus("2026-12-15", "ArrowUp")).toBe("2026-12-08");
        expect(moveFocus("2026-12-28", "ArrowDown")).toBe("2027-01-04");
    });

    test("moves by a month with Page Up and Page Down, keeping the day or the month's last day", () => {
        expect(moveFocus("2026-12-15", "PageUp")).toBe("2026-11-15");
        expect(moveFocus("2026-01-31", "PageDown")).toBe("2026-02-28");
    });

    test("goes to the start and the end of the week, which starts on Monday", () => {
        expect(moveFocus("2026-12-16", "Home")).toBe("2026-12-14");
        expect(moveFocus("2026-12-16", "End")).toBe("2026-12-20");
    });

    test("ignores other keys", () => {
        expect(moveFocus("2026-12-15", "a")).toBeNull();
    });
});

describe("isWithin", () => {
    test("treats an empty limit as no limit", () => {
        expect(isWithin("2026-12-15", "", "")).toBe(true);
    });

    test("includes both limits", () => {
        expect(isWithin("2026-12-10", "2026-12-10", "2026-12-20")).toBe(true);
        expect(isWithin("2026-12-20", "2026-12-10", "2026-12-20")).toBe(true);
        expect(isWithin("2026-12-09", "2026-12-10", "")).toBe(false);
        expect(isWithin("2026-12-21", "", "2026-12-20")).toBe(false);
    });
});
