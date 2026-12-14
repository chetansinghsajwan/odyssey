import { describe, expect, test } from "vitest";
import { isNewTaskShortcut, isSubmitShortcut, isTypingTarget } from "./keys";

/** Builds a key press with no modifiers on a plain target. */
function press(overrides: Record<string, unknown> = {}) {
    return {
        key: "n",
        ctrlKey: false,
        metaKey: false,
        altKey: false,
        target: { tagName: "BODY" } as unknown as EventTarget,
        ...overrides,
    };
}

describe("isTypingTarget", () => {
    test("is true for fields and editable content", () => {
        for (const tagName of ["INPUT", "TEXTAREA", "SELECT"]) {
            expect(isTypingTarget({ tagName } as unknown as EventTarget)).toBe(
                true,
            );
        }
        expect(
            isTypingTarget({
                tagName: "DIV",
                isContentEditable: true,
            } as unknown as EventTarget),
        ).toBe(true);
    });

    test("is false for other elements and for nothing", () => {
        expect(
            isTypingTarget({ tagName: "BUTTON" } as unknown as EventTarget),
        ).toBe(false);
        expect(isTypingTarget(null)).toBe(false);
    });
});

describe("isNewTaskShortcut", () => {
    test("accepts a bare N in either case", () => {
        expect(isNewTaskShortcut(press())).toBe(true);
        expect(isNewTaskShortcut(press({ key: "N" }))).toBe(true);
    });

    test("ignores N with a modifier or while typing", () => {
        expect(isNewTaskShortcut(press({ ctrlKey: true }))).toBe(false);
        expect(isNewTaskShortcut(press({ metaKey: true }))).toBe(false);
        expect(isNewTaskShortcut(press({ altKey: true }))).toBe(false);
        expect(
            isNewTaskShortcut(
                press({
                    target: { tagName: "INPUT" } as unknown as EventTarget,
                }),
            ),
        ).toBe(false);
    });

    test("ignores other keys", () => {
        expect(isNewTaskShortcut(press({ key: "m" }))).toBe(false);
    });
});

describe("isSubmitShortcut", () => {
    test("needs Enter with Ctrl or Cmd", () => {
        expect(isSubmitShortcut(press({ key: "Enter", ctrlKey: true }))).toBe(
            true,
        );
        expect(isSubmitShortcut(press({ key: "Enter", metaKey: true }))).toBe(
            true,
        );
        expect(isSubmitShortcut(press({ key: "Enter" }))).toBe(false);
    });
});
