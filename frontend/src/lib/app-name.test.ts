import { expect, test } from "vitest";
import { appName } from "./app-name";

// The product name is Odyssey, so a rename must be deliberate.
test("the app is named Odyssey", () => {
    expect(appName).toBe("Odyssey");
});
