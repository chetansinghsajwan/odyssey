import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { Session } from "./session.svelte";
import type { TokenStorage } from "./storage";
import { endOnUnauthorized } from "./unauthorized";

const user = { id: "u1", email: "a@b.c", displayName: "Ann" };

/** Keeps the token in memory, so a test needs no browser. */
function memoryStorage(
    token: string | null,
): TokenStorage & { token: string | null } {
    const storage = {
        token,
        load: () => storage.token,
        save: (value: string) => {
            storage.token = value;
        },
        clear: () => {
            storage.token = null;
        },
    };

    return storage;
}

/** Builds a signed-in session whose client answers every request with the status. */
async function makeSignedIn(status: (path: string) => number) {
    const storage = memoryStorage("tok-1");
    const fakeFetch: typeof fetch = async (input) => {
        const path = new URL((input as Request).url).pathname;
        const code = status(path);

        return new Response(
            code === 200 && path === "/me"
                ? JSON.stringify(user)
                : JSON.stringify({ message: "no" }),
            { status: code, headers: { "Content-Type": "application/json" } },
        );
    };
    const client = createApiClient("http://api.test", fakeFetch);
    const session = new Session(client, storage);

    await session.restore();
    client.use({
        onRequest({ request }) {
            request.headers.set("Authorization", `Bearer ${session.token}`);

            return request;
        },
    });
    client.use(endOnUnauthorized(session));

    return { client, session, storage };
}

describe("endOnUnauthorized", () => {
    test("a 401 from a data route ends the session and clears the token", async () => {
        const { client, session, storage } = await makeSignedIn((path) =>
            path === "/me" ? 200 : 401,
        );

        expect(session.status).toBe("signed-in");

        await client.GET("/workspaces");

        expect(session.status).toBe("signed-out");
        expect(session.user).toBeNull();
        expect(storage.token).toBeNull();
    });

    test("a 401 from an auth route keeps the session", async () => {
        const { client, session, storage } = await makeSignedIn((path) =>
            path === "/me" ? 200 : 401,
        );

        await client.POST("/auth/sign-in", {
            body: { email: "a@b.c", password: "wrong" },
        });

        expect(session.status).toBe("signed-in");
        expect(storage.token).toBe("tok-1");
    });

    test("another error keeps the session", async () => {
        const { client, session } = await makeSignedIn((path) =>
            path === "/me" ? 200 : 500,
        );

        await client.GET("/workspaces");

        expect(session.status).toBe("signed-in");
    });

    test("a late answer for an old token keeps a newer session", async () => {
        const { session } = await makeSignedIn(() => 200);

        session.expire("tok-old");

        expect(session.status).toBe("signed-in");
    });
});
