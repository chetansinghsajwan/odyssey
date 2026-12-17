import { describe, expect, test } from "vitest";
import { Logger, type LogSink } from "./logger";
import { logUncaughtErrors } from "./uncaught";

/** Builds a logger and a list of the messages it wrote. */
function makeLog() {
    const messages: string[] = [];
    const sink: LogSink = {
        write: (level, message) => messages.push(`${level}: ${message}`),
    };

    return { log: new Logger(sink, "debug"), messages };
}

/** Builds an event with the fields a browser adds to an error or a rejection event. */
function makeEvent(type: string, fields: object): Event {
    return Object.assign(new Event(type), fields);
}

describe("logUncaughtErrors", () => {
    test("logs a script error and a rejected promise", () => {
        const target = new EventTarget();
        const { log, messages } = makeLog();

        logUncaughtErrors(target, log);
        target.dispatchEvent(makeEvent("error", { message: "boom" }));
        target.dispatchEvent(makeEvent("unhandledrejection", { reason: "no" }));

        expect(messages).toEqual([
            "error: uncaught error: boom",
            "error: a promise failed and nothing handled it",
        ]);
    });

    test("stops logging once the listeners are removed", () => {
        const target = new EventTarget();
        const { log, messages } = makeLog();

        logUncaughtErrors(target, log)();
        target.dispatchEvent(makeEvent("error", { message: "boom" }));

        expect(messages).toEqual([]);
    });
});
