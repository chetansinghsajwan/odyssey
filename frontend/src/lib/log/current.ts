import { consoleSink, Logger } from "./logger";

/**
 * The app's one logger. A development build shows every level, and a production build leaves out
 * the debug entries.
 */
export const log = new Logger(
    consoleSink,
    import.meta.env.DEV ? "debug" : "info",
);
