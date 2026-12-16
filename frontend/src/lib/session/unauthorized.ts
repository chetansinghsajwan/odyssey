import type { Middleware } from "openapi-fetch";
import type { Session } from "./session.svelte";

/** The prefix of the sign-up, sign-in and sign-out routes, where a 401 is part of the answer. */
const authPath = "/auth/";

/**
 * Returns the middleware that ends the session when any route other than the auth routes answers
 * 401, which means the token expired or was revoked. The layout then sends the user to sign in.
 */
export function endOnUnauthorized(
    session: Pick<Session, "expire">,
): Middleware {
    return {
        onResponse({ request, response }) {
            if (
                response.status !== 401 ||
                new URL(request.url).pathname.includes(authPath)
            ) {
                return;
            }

            const token = request.headers
                .get("Authorization")
                ?.replace(/^Bearer /, "");

            if (token) {
                session.expire(token);
            }
        },
    };
}
