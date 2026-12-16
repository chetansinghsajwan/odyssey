import { describe, expect, test } from "vitest";
import { budgetLabel, budgetProgress } from "./budgets";

describe("budgetProgress", () => {
    test("is ok under 90 percent", () => {
        expect(budgetProgress(8_999, 10_000)).toMatchObject({
            state: "ok",
            barPercent: 90,
        });
    });

    test("turns near from exactly 90 percent up to the budget", () => {
        expect(budgetProgress(9_000, 10_000).state).toBe("near");
        expect(budgetProgress(10_000, 10_000)).toMatchObject({
            state: "near",
            barPercent: 100,
        });
    });

    test("turns over beyond the budget and fills the bar", () => {
        expect(budgetProgress(15_000, 10_000)).toEqual({
            state: "over",
            barPercent: 100,
            spentPercent: 150,
            overMinor: 5_000,
        });
    });

    test("treats any spending against a zero budget as over", () => {
        expect(budgetProgress(1, 0).state).toBe("over");
        expect(budgetProgress(0, 0).state).toBe("ok");
    });
});

describe("budgetLabel", () => {
    test("writes whole rupees", () => {
        expect(budgetLabel(482_000, 800_000)).toBe("₹ 4,820 of ₹ 8,000");
        expect(budgetLabel(180_000, 150_000)).toBe("₹ 300 over");
    });

    test("writes the budget in its own currency", () => {
        expect(budgetLabel(482_000, 800_000, "USD")).toBe("$4,820 of $8,000");
        expect(budgetLabel(180_000, 150_000, "EUR")).toBe("€300 over");
    });
});
