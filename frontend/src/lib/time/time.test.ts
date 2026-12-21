import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { Time, type TimeEntry } from "./time.svelte";

/** Builds an entry for the fake server. */
function makeEntry(overrides: Partial<TimeEntry> = {}): TimeEntry {
    return {
        id: "e1",
        description: "Write",
        startedAt: "2026-12-14T09:00:00Z",
        durationSeconds: 600,
        isRunning: false,
        createdAt: "2026-12-14T09:00:00Z",
        updatedAt: "2026-12-14T09:00:00Z",
        ...overrides,
    };
}

/** One request the fake server received. */
type Call = { method: string; path: string; body: unknown };

/** A reply to a request: a status and a JSON body. */
type Reply = { status: number; body?: unknown };

/** Builds a store whose API client talks to a fake server that answers through `reply`. */
function makeTime(reply: (call: Call) => Reply) {
    const calls: Call[] = [];

    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        const text = await request.text();
        const call = {
            method: request.method,
            path: new URL(request.url).pathname,
            body: text === "" ? undefined : JSON.parse(text),
        };

        calls.push(call);

        const answer = reply(call);

        return new Response(
            answer.body === undefined ? null : JSON.stringify(answer.body),
            {
                status: answer.status,
                headers: { "Content-Type": "application/json" },
            },
        );
    };

    return {
        time: new Time(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

describe("Time", () => {
    test("loads the entries and finds the running timer", async () => {
        const { time, calls } = makeTime(() => ({
            status: 200,
            body: [
                makeEntry({
                    id: "r",
                    isRunning: true,
                    durationSeconds: undefined,
                }),
                makeEntry(),
            ],
        }));

        await time.load("w1");

        expect(calls[0]).toMatchObject({
            method: "GET",
            path: "/workspaces/w1/time",
        });
        expect(time.state).toBe("ready");
        expect(time.running?.id).toBe("r");
    });

    test("shows the message of a failed load", async () => {
        const { time } = makeTime(() => ({
            status: 500,
            body: { message: "Broken." },
        }));

        await time.load("w1");

        expect(time.state).toBe("failed");
        expect(time.message).toBe("Broken.");
    });

    test("starts the timer and reads the list again", async () => {
        const list = [makeEntry()];
        const { time, calls } = makeTime((call) => {
            if (call.method === "POST") {
                list.unshift(
                    makeEntry({
                        id: "r",
                        isRunning: true,
                        durationSeconds: undefined,
                    }),
                );

                return { status: 201, body: list[0] };
            }

            return { status: 200, body: list };
        });

        await time.load("w1");
        const answer = await time.start({ description: "Focus" });

        expect(answer.ok).toBe(true);
        expect(calls.find((call) => call.method === "POST")).toMatchObject({
            path: "/workspaces/w1/time/start",
            body: { description: "Focus" },
        });
        expect(time.running?.id).toBe("r");
    });

    test("stops the timer", async () => {
        let stopped = false;
        const { time, calls } = makeTime((call) => {
            if (call.method === "POST") {
                stopped = true;

                return { status: 200, body: makeEntry({ id: "r" }) };
            }

            return {
                status: 200,
                body: [
                    stopped
                        ? makeEntry({ id: "r" })
                        : makeEntry({
                              id: "r",
                              isRunning: true,
                              durationSeconds: undefined,
                          }),
                ],
            };
        });

        await time.load("w1");
        await time.stop("r");

        expect(
            calls.some((call) => call.path === "/workspaces/w1/time/r/stop"),
        ).toBe(true);
        expect(time.running).toBeUndefined();
    });

    test("removes a deleted entry from the list", async () => {
        const { time } = makeTime((call) =>
            call.method === "DELETE"
                ? { status: 204 }
                : { status: 200, body: [makeEntry()] },
        );

        await time.load("w1");
        const answer = await time.delete("e1");

        expect(answer.ok).toBe(true);
        expect(time.items).toEqual([]);
    });

    test("keeps the entry when the delete fails", async () => {
        const { time } = makeTime((call) =>
            call.method === "DELETE"
                ? { status: 404, body: { message: "Gone." } }
                : { status: 200, body: [makeEntry()] },
        );

        await time.load("w1");
        const answer = await time.delete("e1");

        expect(answer).toMatchObject({ ok: false, message: "Gone." });
        expect(time.items).toHaveLength(1);
    });
});
