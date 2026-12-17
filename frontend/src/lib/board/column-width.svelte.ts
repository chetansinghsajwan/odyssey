import { log } from "../log/current";
import {
    clampColumnWidth,
    defaultColumnWidth,
    parseColumnWidth,
} from "./column-width.ts";
import type { ColumnWidthStorage } from "./column-width-storage.ts";

/** How wide the board columns are. Settings changes it, and the board reads it. */
export class ColumnWidth {
    /** The width in rem. */
    rem = $state(defaultColumnWidth);

    /** Where the width is kept between visits. */
    readonly #storage: ColumnWidthStorage;

    /** Creates a store that starts from the stored width. A stored width that is not valid is dropped with a log line. */
    constructor(storage: ColumnWidthStorage) {
        this.#storage = storage;

        const stored = storage.load();
        const width = parseColumnWidth(stored);

        if (stored !== null && width === null) {
            log.warn(
                `the stored column width "${stored}" is not valid, so the default is used`,
            );
            storage.clear();

            return;
        }

        if (width !== null) {
            this.rem = width;
        }
    }

    /** True when the width is not the default. */
    get isChanged(): boolean {
        return this.rem !== defaultColumnWidth;
    }

    /** Sets the width, kept within the allowed range, and remembers it. */
    set(width: number): void {
        this.rem = clampColumnWidth(width);
        this.#storage.save(this.rem);
    }

    /** Goes back to the default width. */
    reset(): void {
        this.rem = defaultColumnWidth;
        this.#storage.clear();
    }
}
