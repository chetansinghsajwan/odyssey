import { describe, expect, it } from "vitest";
import { providers, unavailableMessage } from "./providers.ts";

describe("providers", () => {
    it("lists Google, Apple, Microsoft and GitHub in order", () => {
        expect(providers.map((provider) => provider.id)).toEqual([
            "google",
            "apple",
            "microsoft",
            "github",
        ]);
    });
});

describe("unavailableMessage", () => {
    it("names the provider", () => {
        expect(unavailableMessage({ id: "apple", name: "Apple" })).toBe(
            "Continue with Apple is not available yet. Use your email for now.",
        );
    });
});
