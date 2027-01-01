/** Keeps the board column width between visits. */
export interface ColumnWidthStorage {
    /** Returns the stored width as text, or null when none is stored. */
    load(): string | null;

    /** Stores a width in rem. */
    save(width: number): void;

    /** Removes the stored width, so the default is used again. */
    clear(): void;
}
