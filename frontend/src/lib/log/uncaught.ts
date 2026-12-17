import type { Logger } from "./logger";

/**
 * Logs the errors that nothing caught: a script error and a promise that failed with no handler.
 * Without this, such a failure only shows in the developer tools of the device it happened on.
 * It returns a function that removes the listeners.
 */
export function logUncaughtErrors(
    target: EventTarget,
    log: Logger,
): () => void {
    const onError = (event: Event) => {
        const { message, error } = event as ErrorEvent;

        log.error(`uncaught error: ${message}`, error);
    };

    const onRejection = (event: Event) => {
        const { reason } = event as PromiseRejectionEvent;

        log.error("a promise failed and nothing handled it", reason);
    };

    target.addEventListener("error", onError);
    target.addEventListener("unhandledrejection", onRejection);

    return () => {
        target.removeEventListener("error", onError);
        target.removeEventListener("unhandledrejection", onRejection);
    };
}
