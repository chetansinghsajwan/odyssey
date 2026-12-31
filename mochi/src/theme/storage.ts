/** Keeps the user's theme choice between visits. */
export interface ThemeStorage {
    /** Returns the stored choice: a theme ID, or null when the user has not picked one. */
    load(): string | null;

    /** Stores a theme ID. */
    save(themeId: string): void;

    /** Removes the stored choice, so the app follows the device again. */
    clear(): void;
}
