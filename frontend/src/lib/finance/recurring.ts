import type { Frequency, RecurringRule } from "./types";

/** The words for how often a transaction repeats, as shown on a row. */
const frequencyLabels: Record<Frequency, string> = {
    weekly: "every week",
    monthly: "every month",
    yearly: "every year",
};

/** The names of the repeat choices in the dialog, with the choice of not repeating first. */
export const repeatChoices: { value: Frequency | ""; label: string }[] = [
    { value: "", label: "Does not repeat" },
    { value: "weekly", label: "Every week" },
    { value: "monthly", label: "Every month" },
    { value: "yearly", label: "Every year" },
];

/** Returns how often a transaction repeats in words, such as `every month`. */
export function frequencyLabel(frequency: Frequency): string {
    return frequencyLabels[frequency];
}

/** Indexes the rules by ID, so a transaction can find the rule it repeats under. */
export function indexRules(rules: RecurringRule[]): Map<string, RecurringRule> {
    return new Map(rules.map((rule) => [rule.id, rule]));
}
