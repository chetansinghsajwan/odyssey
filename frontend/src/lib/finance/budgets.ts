import { formatMoney } from "./money";

/** How far a category is through its monthly budget. */
export type BudgetState =
    /** Under 90 percent. */
    | "ok"
    /** From 90 percent up to the budget itself. */
    | "near"
    /** Spent more than the budget. */
    | "over";

/** The numbers a progress bar and its label need. */
export type BudgetProgress = {
    state: BudgetState;

    /** The width of the bar, 0 to 100. It stops at 100 when the budget is exceeded. */
    barPercent: number;

    /** The share of the budget spent, rounded, which may be over 100. */
    spentPercent: number;

    /** How much is spent beyond the budget, in minor units, or 0. */
    overMinor: number;
};

/**
 * Works out the progress of spending against a budget. It compares with integers, so `near`
 * starts at exactly 90 percent: yellow from 90 percent, red only when the budget is exceeded.
 * A budget of zero is exceeded by any spending.
 */
export function budgetProgress(
    spentMinor: number,
    budgetMinor: number,
): BudgetProgress {
    const overMinor = Math.max(0, spentMinor - budgetMinor);

    if (budgetMinor <= 0) {
        const hasSpending = spentMinor > 0;

        return {
            state: hasSpending ? "over" : "ok",
            barPercent: hasSpending ? 100 : 0,
            spentPercent: hasSpending ? 100 : 0,
            overMinor,
        };
    }

    const spentPercent = Math.round((spentMinor * 100) / budgetMinor);
    const state: BudgetState =
        spentMinor > budgetMinor
            ? "over"
            : spentMinor * 10 >= budgetMinor * 9
              ? "near"
              : "ok";

    return {
        state,
        barPercent: Math.min(100, Math.max(0, spentPercent)),
        spentPercent,
        overMinor,
    };
}

/** The CSS color of a progress bar in each state. */
export const budgetColors: Record<BudgetState, string> = {
    ok: "var(--accent)",
    near: "var(--warning)",
    over: "var(--danger)",
};

/**
 * Writes the label of a budget in whole units of its currency: `₹ 4,820 of ₹ 8,000`, or `₹ 300 over`
 * when exceeded. Without a currency it is the workspace's.
 */
export function budgetLabel(
    spentMinor: number,
    budgetMinor: number,
    currency?: string,
): string {
    const progress = budgetProgress(spentMinor, budgetMinor);

    if (progress.state === "over") {
        return `${formatMoney(progress.overMinor, { decimals: false, currency })} over`;
    }

    return `${formatMoney(spentMinor, { decimals: false, currency })} of ${formatMoney(budgetMinor, { decimals: false, currency })}`;
}
