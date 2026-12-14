import type { Category } from "./types";

/** The CSS color for a category's own color number, such as `var(--c2)`. */
export function categoryColor(colorIndex: number): string {
    return `var(--c${colorIndex})`;
}

/** The color of the "Uncategorized" group, which has no category to take a color from. */
export const uncategorizedColor = "var(--text-muted)";

/** The name shown for expenses that have no category. */
export const uncategorizedName = "Uncategorized";

/** A category shown in a chart: a stable key, a name and a color. */
export type CategoryLook = {
    /** The category ID, or null for expenses without a category. */
    categoryId: string | null;
    name: string;
    color: string;
};

/**
 * Returns how a category is drawn in every chart: its own name and color. An ID that is null, or
 * that no longer matches a category, is drawn as "Uncategorized", so a deleted category still
 * adds up in the totals.
 */
export function lookOf(
    categoryId: string | null | undefined,
    categories: Map<string, Category>,
): CategoryLook {
    const category = categoryId ? categories.get(categoryId) : undefined;

    if (!category) {
        return {
            categoryId: null,
            name: uncategorizedName,
            color: uncategorizedColor,
        };
    }

    return {
        categoryId: category.id,
        name: category.name,
        color: categoryColor(category.colorIndex),
    };
}
