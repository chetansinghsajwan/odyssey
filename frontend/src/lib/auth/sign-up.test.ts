import { describe, expect, it } from "vitest";
import {
    detailsComplete,
    passwordLongEnough,
    signUpSteps,
    stepIndex,
} from "./sign-up.ts";

describe("detailsComplete", () => {
    it("needs a name and an email address", () => {
        expect(detailsComplete("Asha", "asha@example.com")).toBe(true);
        expect(detailsComplete("  ", "asha@example.com")).toBe(false);
        expect(detailsComplete("Asha", "asha")).toBe(false);
    });
});

describe("stepIndex", () => {
    it("shows the password step only when asked and the details are done", () => {
        expect(stepIndex("2", true)).toBe(1);
        expect(stepIndex("2", false)).toBe(0);
        expect(stepIndex(null, true)).toBe(0);
        expect(stepIndex("9", true)).toBe(0);
    });

    it("never points past the last step", () => {
        expect(stepIndex("2", true)).toBeLessThan(signUpSteps.length);
    });
});

describe("passwordLongEnough", () => {
    it("accepts eight characters and no fewer", () => {
        expect(passwordLongEnough("1234567")).toBe(false);
        expect(passwordLongEnough("12345678")).toBe(true);
    });
});
