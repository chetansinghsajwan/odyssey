import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { type Note, Notes } from "./notes.svelte";

/** Builds a note for the fake server. */
function makeNote(overrides: Partial<Note> = {}): Note {
    return {
        id: "n1",
        body: "Slept well",
        notedAt: "2026-12-14T09:00:00Z",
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
function makeNotes(reply: (call: Call) => Reply) {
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
        notes: new Notes(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

describe("Notes", () => {
    test("loads the notes of a workspace", async () => {
        const { notes, calls } = makeNotes(() => ({
            status: 200,
            body: [makeNote()],
        }));

        await notes.load("w1");

        expect(calls[0]).toMatchObject({
            method: "GET",
            path: "/workspaces/w1/notes",
        });
        expect(notes.state).toBe("ready");
        expect(notes.items.map((note) => note.id)).toEqual(["n1"]);
    });

    test("shows the message of a failed load", async () => {
        const { notes } = makeNotes(() => ({
            status: 500,
            body: { message: "Broken." },
        }));

        await notes.load("w1");

        expect(notes.state).toBe("failed");
        expect(notes.message).toBe("Broken.");
    });

    test("writes a note and reads the list again", async () => {
        const list = [makeNote()];
        const { notes, calls } = makeNotes((call) => {
            if (call.method === "POST") {
                list.unshift(makeNote({ id: "n2", body: "New" }));

                return { status: 201, body: list[0] };
            }

            return { status: 200, body: list };
        });

        await notes.load("w1");
        const answer = await notes.create({ body: "New" });

        expect(answer.ok).toBe(true);
        expect(calls.find((call) => call.method === "POST")?.body).toEqual({
            body: "New",
        });
        expect(notes.items.map((note) => note.id)).toEqual(["n2", "n1"]);
    });

    test("removes a deleted note from the list", async () => {
        const { notes } = makeNotes((call) =>
            call.method === "DELETE"
                ? { status: 204 }
                : { status: 200, body: [makeNote()] },
        );

        await notes.load("w1");
        const answer = await notes.delete("n1");

        expect(answer.ok).toBe(true);
        expect(notes.items).toEqual([]);
    });

    test("keeps the note when the delete fails", async () => {
        const { notes } = makeNotes((call) =>
            call.method === "DELETE"
                ? { status: 404, body: { message: "Gone." } }
                : { status: 200, body: [makeNote()] },
        );

        await notes.load("w1");
        const answer = await notes.delete("n1");

        expect(answer).toMatchObject({ ok: false, message: "Gone." });
        expect(notes.items).toHaveLength(1);
    });
});
