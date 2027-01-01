/** The narrowest and widest a board column can be, in rem, and the step the setting moves by. */
export const minColumnWidth = 14;
export const maxColumnWidth = 32;
export const columnWidthStep = 1;

/** The width in rem when nobody has chosen one. */
export const defaultColumnWidth = 18;

/** Returns the width kept within the allowed range and rounded to a whole step. */
export function clampColumnWidth(width: number): number {
    const stepped = Math.round(width / columnWidthStep) * columnWidthStep;

    return Math.min(maxColumnWidth, Math.max(minColumnWidth, stepped));
}

/** Reads a stored width. Returns null when the text is not a number in the allowed range. */
export function parseColumnWidth(text: string | null): number | null {
    if (text === null) {
        return null;
    }

    const width = Number(text);

    if (
        !Number.isFinite(width) ||
        width < minColumnWidth ||
        width > maxColumnWidth
    ) {
        return null;
    }

    return clampColumnWidth(width);
}
