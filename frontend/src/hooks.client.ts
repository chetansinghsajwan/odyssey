import { wobblePresses } from "@odyssey/mochi/press.ts";
import type { ClientInit, HandleClientError } from "@sveltejs/kit/hooks";
import { log } from "#lib/log/current.ts";
import { logUncaughtErrors } from "#lib/log/uncaught.ts";

/**
 * Starts logging the errors that nothing catches and makes every button swell on press, once the
 * app starts in the browser.
 */
export const init: ClientInit = () => {
    logUncaughtErrors(window, log);
    wobblePresses(document);
};

/**
 * Logs an error SvelteKit caught while it loaded or showed a page. It returns nothing, so the user
 * sees SvelteKit's own error page.
 */
export const handleError: HandleClientError = ({ kind, error, event }) => {
    const path = event.url.pathname;

    if (kind === "unknown") {
        log.error(`unexpected error on ${path}`, error);
        return;
    }

    log.warn(`error on ${path}: ${error.message}`);
};
