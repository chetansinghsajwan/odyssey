import { createApiClient } from "../api/client";
import { Finance } from "./finance.svelte";
import { accounts, categories } from "./fixtures";
import type { Transaction } from "./types";

/** One request the fake server received. */
export type Call = {
    method: string;
    path: string;
    search: string;
    contentType: string | null;
    body: string;
};

/** A reply: a status and a JSON body, or raw bytes with a content type. */
export type Reply = { status: number; body?: unknown; bytes?: Blob };

/**
 * Builds a store whose API client talks to a fake server that answers through `reply`. A request
 * waits for the promise `gate` returns for it first, so a test can hold requests back and let
 * them finish later.
 */
export function makeFinance(
    reply: (call: Call) => Reply,
    gate?: (call: Call) => Promise<unknown> | undefined,
) {
    const calls: Call[] = [];

    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        const call: Call = {
            method: request.method,
            path: new URL(request.url).pathname,
            search: new URL(request.url).search,
            contentType: request.headers.get("content-type"),
            body: await request.text(),
        };

        calls.push(call);

        await gate?.(call);

        const answer = reply(call);

        if (answer.bytes) {
            return new Response(answer.bytes, {
                status: answer.status,
                headers: { "Content-Type": answer.bytes.type },
            });
        }

        return new Response(
            answer.body === undefined ? null : JSON.stringify(answer.body),
            {
                status: answer.status,
                headers: { "Content-Type": "application/json" },
            },
        );
    };

    return {
        finance: new Finance(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

/** Answers the reads a load makes. */
export function loadReply(month: Transaction[]): (call: Call) => Reply {
    return (call) => {
        if (call.path === "/workspaces") {
            return {
                status: 200,
                body: [
                    {
                        id: "w1",
                        name: "P",
                        isPersonal: true,
                        timeZone: "Asia/Kolkata",
                    },
                ],
            };
        }
        if (call.path.endsWith("/accounts"))
            return { status: 200, body: accounts };
        if (call.path.endsWith("/categories"))
            return { status: 200, body: categories };
        if (call.path.endsWith("/transactions"))
            return { status: 200, body: month };

        return { status: 200, body: [] };
    };
}
