import { log } from "../log/current";
import { unreachableMessage } from "./errors";
import type { components } from "./schema";

/** The outcome of a request: its value on success, or the message to show the user. */
export type Outcome<T> =
    | { ok: true; data: T }
    | {
          ok: false;
          message: string;
          /** The HTTP status of the answer, or undefined when the server could not be reached. */
          status?: number;
      };

/** The shape of an API answer, which the typed client returns for every request. */
export type Answer<T> = {
    data?: T;
    error?: components["schemas"]["Error"];
    response: Response;
};

/** Describes a failed answer that came without an error message. */
export function failureMessage(response: Response): string {
    return `The server answered ${response.status}. Try again.`;
}

/** Sends a request and turns its answer into an outcome with the body. It never throws. */
export async function send<T>(
    request: () => Promise<Answer<T>>,
): Promise<Outcome<T>> {
    try {
        const { data, error, response } = await request();

        if (data !== undefined) {
            return { ok: true, data };
        }

        return {
            ok: false,
            message: error?.message ?? failureMessage(response),
            status: response.status,
        };
    } catch (error) {
        log.error("the request failed", error);

        return { ok: false, message: unreachableMessage };
    }
}

/** Sends a request whose success has no body, such as a delete. It never throws. */
export async function sendEmpty(
    request: () => Promise<Answer<unknown>>,
): Promise<Outcome<null>> {
    try {
        const { error, response } = await request();

        if (response.ok) {
            return { ok: true, data: null };
        }

        return {
            ok: false,
            message: error?.message ?? failureMessage(response),
            status: response.status,
        };
    } catch (error) {
        log.error("the request failed", error);

        return { ok: false, message: unreachableMessage };
    }
}
