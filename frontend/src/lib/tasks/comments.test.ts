import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import {
    type Comment,
    commentProblem,
    maxCommentLength,
    TaskComments,
} from "./comments.svelte";

/** Builds a comment for the fake server. */
function makeComment(overrides: Partial<Comment> = {}): Comment {
    return {
        id: "c1",
        taskId: "t1",
        authorId: "u1",
        authorName: "Ada",
        body: "Hello",
        createdAt: "2026-12-14T09:00:00Z",
        updatedAt: "2026-12-14T09:00:00Z",
        ...overrides,
    };
}

/** One request the fake server received. */
type Call = { method: string; path: string; body: unknown };

/** A reply to a request: a status and a JSON body. */
type Reply = { status: number; body?: unknown };

/** Builds a store for workspace `w1` whose client talks to a fake server answering through `reply`. */
function makeStore(reply: (call: Call) => Reply | Promise<Reply>) {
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

        const answer = await reply(call);

        return new Response(
            answer.body === undefined ? null : JSON.stringify(answer.body),
            {
                status: answer.status,
                headers: { "Content-Type": "application/json" },
            },
        );
    };

    return {
        store: new TaskComments(
            createApiClient("http://api.test", fakeFetch),
            () => "w1",
        ),
        calls,
    };
}

describe("commentProblem", () => {
    test("refuses empty and blank text", () => {
        expect(commentProblem("")).not.toBeNull();
        expect(commentProblem("  \n ")).not.toBeNull();
    });

    test("refuses text over the limit and allows the limit itself", () => {
        expect(commentProblem("x".repeat(maxCommentLength + 1))).toMatch(
            /4000/,
        );
        expect(commentProblem("x".repeat(maxCommentLength))).toBeNull();
    });
});

describe("load", () => {
    test("reads the comments of a task", async () => {
        const { store, calls } = makeStore(() => ({
            status: 200,
            body: [makeComment(), makeComment({ id: "c2" })],
        }));

        await store.load("t1");

        expect(store.state).toBe("ready");
        expect(store.comments.map((c) => c.id)).toEqual(["c1", "c2"]);
        expect(calls[0].path).toBe("/workspaces/w1/tasks/t1/comments");
    });

    test("fails with the server's message", async () => {
        const { store } = makeStore(() => ({
            status: 404,
            body: { message: "The task does not exist." },
        }));

        await store.load("t1");

        expect(store.state).toBe("failed");
        expect(store.message).toBe("The task does not exist.");
    });

    test("fails with a message when the server cannot be reached", async () => {
        const store = new TaskComments(
            createApiClient("http://api.test", async () => {
                throw new TypeError("offline");
            }),
            () => "w1",
        );

        await store.load("t1");

        expect(store.state).toBe("failed");
        expect(store.message).toMatch(/Could not reach the server/);
    });

    test("drops an answer for a task the user has left", async () => {
        const { store } = makeStore(async (call) => {
            if (call.path.includes("/t-slow/")) {
                await new Promise((resolve) => setTimeout(resolve, 20));

                return { status: 200, body: [makeComment({ id: "slow" })] };
            }

            return { status: 200, body: [makeComment({ id: "fast" })] };
        });

        const slow = store.load("t-slow");
        await store.load("t-fast");
        await slow;

        expect(store.comments.map((c) => c.id)).toEqual(["fast"]);
    });
});

describe("add", () => {
    test("posts the text and appends the new comment", async () => {
        const { store, calls } = makeStore((call) =>
            call.method === "POST"
                ? { status: 201, body: makeComment({ id: "c2", body: "New" }) }
                : { status: 200, body: [makeComment()] },
        );

        await store.load("t1");

        expect(await store.add("New")).toBe(true);
        expect(store.comments.map((c) => c.id)).toEqual(["c1", "c2"]);
        expect(calls.at(-1)?.body).toEqual({ body: "New" });
        expect(store.busy).toBe(false);
    });

    test("does not call the server for blank text", async () => {
        const { store, calls } = makeStore(() => ({ status: 200, body: [] }));

        await store.load("t1");

        expect(await store.add("   ")).toBe(false);
        expect(store.message).not.toBeNull();
        expect(calls).toHaveLength(1);
    });

    test("shows the server's message and keeps the list when it fails", async () => {
        const { store } = makeStore((call) =>
            call.method === "POST"
                ? { status: 400, body: { message: "The comment is too long." } }
                : { status: 200, body: [makeComment()] },
        );

        await store.load("t1");

        expect(await store.add("x")).toBe(false);
        expect(store.message).toBe("The comment is too long.");
        expect(store.comments).toHaveLength(1);
    });
});

describe("edit", () => {
    test("replaces the comment with the changed one", async () => {
        const { store, calls } = makeStore((call) =>
            call.method === "PUT"
                ? { status: 200, body: makeComment({ body: "Edited" }) }
                : { status: 200, body: [makeComment()] },
        );

        await store.load("t1");

        expect(await store.edit("c1", "Edited")).toBe(true);
        expect(store.comments[0].body).toBe("Edited");
        expect(calls.at(-1)?.path).toBe("/workspaces/w1/tasks/t1/comments/c1");
    });

    test("shows the 403 message for another user's comment", async () => {
        const { store } = makeStore((call) =>
            call.method === "PUT"
                ? {
                      status: 403,
                      body: {
                          message: "Only the author can change a comment.",
                      },
                  }
                : { status: 200, body: [makeComment()] },
        );

        await store.load("t1");

        expect(await store.edit("c1", "Hijack")).toBe(false);
        expect(store.message).toBe("Only the author can change a comment.");
        expect(store.comments[0].body).toBe("Hello");
    });
});

describe("remove", () => {
    test("drops the comment after a 204", async () => {
        const { store, calls } = makeStore((call) =>
            call.method === "DELETE"
                ? { status: 204 }
                : {
                      status: 200,
                      body: [makeComment(), makeComment({ id: "c2" })],
                  },
        );

        await store.load("t1");

        expect(await store.remove("c1")).toBe(true);
        expect(store.comments.map((c) => c.id)).toEqual(["c2"]);
        expect(calls.at(-1)?.method).toBe("DELETE");
    });

    test("keeps the comment and shows a message when it fails", async () => {
        const { store } = makeStore((call) =>
            call.method === "DELETE"
                ? { status: 500 }
                : { status: 200, body: [makeComment()] },
        );

        await store.load("t1");

        expect(await store.remove("c1")).toBe(false);
        expect(store.message).toMatch(/500/);
        expect(store.comments).toHaveLength(1);
    });
});

describe("reset", () => {
    test("forgets the comments", async () => {
        const { store } = makeStore(() => ({
            status: 200,
            body: [makeComment()],
        }));

        await store.load("t1");
        store.reset();

        expect(store.comments).toEqual([]);
        expect(store.state).toBe("idle");
    });
});
