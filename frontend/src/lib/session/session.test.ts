import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { Session } from "./session.svelte";
import type { TokenStorage } from "./storage";

/** One request the fake server received. */
type Call = { method: string; path: string; authorization: string | null };

/** The answer the fake server gives to a request: a status and a JSON body, or a thrown error. */
type Reply = { status: number; body?: unknown } | Error;

/** Keeps the token in memory, so a test needs no browser. */
function memoryStorage(
    token: string | null = null,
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

/** Builds a session whose API client talks to a fake server that answers with the replies in order. */
function makeSession(replies: Reply[], storage: TokenStorage) {
    const calls: Call[] = [];

    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        calls.push({
            method: request.method,
            path: new URL(request.url).pathname,
            authorization: request.headers.get("Authorization"),
        });

        const reply = replies.shift();
        if (reply === undefined) {
            throw new Error("the fake server has no reply left");
        }

        if (reply instanceof Error) {
            throw reply;
        }

        return new Response(
            reply.body === undefined ? null : JSON.stringify(reply.body),
            {
                status: reply.status,
                headers: { "Content-Type": "application/json" },
            },
        );
    };

    const session = new Session(
        createApiClient("http://api.test", fakeFetch),
        storage,
    );

    return { session, calls };
}

/** A user the fake server returns. */
const ada = {
    id: "0191a5f0-0000-7000-8000-000000000001",
    email: "ada@example.com",
    displayName: "Ada",
};

describe("restore", () => {
    test("is signed out without a stored token, and asks the server nothing", async () => {
        const { session, calls } = makeSession([], memoryStorage());

        await session.restore();

        expect(session.status).toBe("signed-out");
        expect(calls).toHaveLength(0);
    });

    test("signs in with a stored token the server accepts", async () => {
        const { session, calls } = makeSession(
            [{ status: 200, body: ada }],
            memoryStorage("abc"),
        );

        await session.restore();

        expect(session.status).toBe("signed-in");
        expect(session.user?.displayName).toBe("Ada");
        expect(calls[0]).toEqual({
            method: "GET",
            path: "/me",
            authorization: "Bearer abc",
        });
    });

    test("removes a stored token the server rejects", async () => {
        const storage = memoryStorage("old");
        const { session } = makeSession(
            [{ status: 401, body: { message: "no" } }],
            storage,
        );

        await session.restore();

        expect(session.status).toBe("signed-out");
        expect(storage.token).toBeNull();
    });

    test("keeps the token and reports unreachable when the server cannot be asked", async () => {
        const storage = memoryStorage("keep");
        const { session } = makeSession(
            [new TypeError("network down")],
            storage,
        );

        await session.restore();

        expect(session.status).toBe("unreachable");
        expect(storage.token).toBe("keep");
    });
});

describe("signIn", () => {
    test("stores the token and signs in", async () => {
        const storage = memoryStorage();
        const { session, calls } = makeSession(
            [{ status: 200, body: { user: ada, token: "fresh" } }],
            storage,
        );

        const message = await session.signIn(
            "ada@example.com",
            "a long enough password",
        );

        expect(message).toBeNull();
        expect(session.status).toBe("signed-in");
        expect(storage.token).toBe("fresh");
        expect(calls[0]).toMatchObject({
            method: "POST",
            path: "/auth/sign-in",
        });
    });

    test("returns the server's message for a wrong password and stays signed out", async () => {
        const storage = memoryStorage();
        const { session } = makeSession(
            [
                {
                    status: 401,
                    body: { message: "the email or the password is wrong" },
                },
            ],
            storage,
        );
        await session.restore();

        const message = await session.signIn("ada@example.com", "wrong");

        expect(message).toBe("the email or the password is wrong");
        expect(session.status).toBe("signed-out");
        expect(storage.token).toBeNull();
    });

    test("returns a connection message when the server cannot be reached", async () => {
        const { session } = makeSession(
            [new TypeError("network down")],
            memoryStorage(),
        );

        const message = await session.signIn(
            "ada@example.com",
            "a long enough password",
        );

        expect(message).toContain("Could not reach the server");
    });
});

describe("signUp", () => {
    test("returns the server's message when the email is taken", async () => {
        const { session } = makeSession(
            [
                {
                    status: 409,
                    body: {
                        message: "an account with this email already exists",
                    },
                },
            ],
            memoryStorage(),
        );

        const message = await session.signUp(
            "ada@example.com",
            "a long enough password",
            "Ada",
        );

        expect(message).toBe("an account with this email already exists");
        expect(session.status).not.toBe("signed-in");
    });
});

describe("signOut", () => {
    test("forgets the user and tells the server", async () => {
        const storage = memoryStorage();
        const { session, calls } = makeSession(
            [
                { status: 200, body: { user: ada, token: "fresh" } },
                { status: 204 },
            ],
            storage,
        );
        await session.signIn("ada@example.com", "a long enough password");

        await session.signOut();

        expect(session.status).toBe("signed-out");
        expect(session.user).toBeNull();
        expect(storage.token).toBeNull();
        expect(calls[1]).toEqual({
            method: "POST",
            path: "/auth/sign-out",
            authorization: "Bearer fresh",
        });
    });
});
