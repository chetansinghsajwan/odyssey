/** How serious a log entry is. A logger drops the entries below its minimum level. */
export type LogLevel = "debug" | "info" | "warn" | "error";

/** The levels from the least to the most serious, which is the order the minimum level uses. */
const levelOrder: readonly LogLevel[] = ["debug", "info", "warn", "error"];

/** Where log entries end up. The app writes to the console, and a test records them. */
export interface LogSink {
    /** Writes one entry. The detail is the error or value that explains the message. */
    write(level: LogLevel, message: string, detail: unknown): void;
}

/** Writes entries to the browser console, which the user can read in the developer tools. */
export const consoleSink: LogSink = {
    write(level, message, detail) {
        if (detail === undefined) {
            console[level](message);
            return;
        }

        console[level](message, detail);
    },
};

/** Records what happens in the app, so a problem on a device can be found afterwards. */
export class Logger {
    readonly #sink: LogSink;
    readonly #minLevel: LogLevel;

    constructor(sink: LogSink, minLevel: LogLevel) {
        this.#sink = sink;
        this.#minLevel = minLevel;
    }

    /** Logs a detail for the developer, such as a value on its way through the app. */
    debug(message: string, detail?: unknown): void {
        this.#log("debug", message, detail);
    }

    /** Logs a normal event worth keeping, such as a sign-in. */
    info(message: string, detail?: unknown): void {
        this.#log("info", message, detail);
    }

    /** Logs a problem the app recovered from, such as storage that is blocked. */
    warn(message: string, detail?: unknown): void {
        this.#log("warn", message, detail);
    }

    /** Logs a failure the user may notice, such as a request that did not finish. */
    error(message: string, detail?: unknown): void {
        this.#log("error", message, detail);
    }

    #log(level: LogLevel, message: string, detail: unknown): void {
        if (levelOrder.indexOf(level) < levelOrder.indexOf(this.#minLevel)) {
            return;
        }

        this.#sink.write(level, message, detail);
    }
}
