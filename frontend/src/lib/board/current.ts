import { ColumnWidth } from "@odyssey/mochi/board/column-width.svelte.ts";
import { log } from "../log/current";
import { browserColumnWidthStorage } from "./column-width-storage.ts";

/** The app's one board column width. Settings changes it, and the board reads it. */
export const columnWidth = new ColumnWidth(
    browserColumnWidthStorage,
    (message) => log.warn(message),
);
