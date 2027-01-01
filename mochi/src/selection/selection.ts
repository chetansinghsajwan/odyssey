/** The ids from one id to another in a list, both included, in list order. Empty when either is missing. */
export function rangeBetween(
    ordered: readonly string[],
    from: string,
    to: string,
): string[] {
    const start = ordered.indexOf(from);
    const end = ordered.indexOf(to);

    if (start === -1 || end === -1) {
        return [];
    }

    return ordered.slice(Math.min(start, end), Math.max(start, end) + 1);
}
