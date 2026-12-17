import { describe, expect, test } from "vitest";
import { Logger, type LogLevel, type LogSink } from "./logger";

type Entry = { level: LogLevel; message: string; detail: unknown };

/** Keeps every entry in a list, so a test can read what was logged. */
function recorder(): LogSink & { entries: Entry[] } {
    const entries: Entry[] = [];

    return {
        entries,
        write: (level, message, detail) =>
            entries.push({ level, message, detail }),
    };
}

describe("Logger", () => {
    test("passes the level, message and detail to the sink", () => {
        const sink = recorder();
        const cause = new Error("disk full");

        new Logger(sink, "debug").error("could not save", cause);

        expect(sink.entries).toEqual([
            { level: "error", message: "could not save", detail: cause },
        ]);
    });

    test("drops the entries below the minimum level", () => {
        const sink = recorder();
        const log = new Logger(sink, "warn");

        log.debug("a");
        log.info("b");
        log.warn("c");
        log.error("d");

        expect(sink.entries.map((entry) => entry.message)).toEqual(["c", "d"]);
    });
});
