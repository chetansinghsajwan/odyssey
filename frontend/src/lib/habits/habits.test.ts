import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { type Habit, Habits } from "./habits.svelte";

/** Builds a habit for the fake server. */
function makeHabit(overrides: Partial<Habit> = {}): Habit {
    return {
        id: "h1",
        name: "Read",
        doneOn: ["2026-12-17"],
        createdAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

/** One request the fake server received. */
type Call = { method: string; path: string };

/** Builds a store whose API client talks to a fake server that lists one habit and accepts the rest. */
function makeHabits() {
    const calls: Call[] = [];

    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        const url = new URL(request.url);

        calls.push({ method: request.method, path: url.pathname });

        if (request.method === "GET") {
            return Response.json([makeHabit()]);
        }

        return new Response(null, { status: 204 });
    };

    return {
        habits: new Habits(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

describe("Habits", () => {
    test("loads the habits with a range that ends today", async () => {
        const { habits, calls } = makeHabits();

        await habits.load("w1");

        expect(calls[0]).toEqual({
            method: "GET",
            path: "/workspaces/w1/habits",
        });
        expect(habits.items.map((habit) => habit.id)).toEqual(["h1"]);
    });

    test("retries the last workspace, and does nothing before a load", async () => {
        const { habits, calls } = makeHabits();

        await habits.retry();
        expect(calls).toHaveLength(0);

        await habits.load("w1");
        await habits.retry();
        expect(calls.map((call) => call.path)).toEqual([
            "/workspaces/w1/habits",
            "/workspaces/w1/habits",
        ]);
    });

    test("ticks a day that was not done and unticks one that was", async () => {
        const { habits, calls } = makeHabits();

        await habits.load("w1");
        await habits.toggle(habits.items[0] as Habit, "2026-12-18");

        expect(calls.at(-1)).toEqual({
            method: "PUT",
            path: "/workspaces/w1/habits/h1/days/2026-12-18",
        });
        expect(habits.items[0]?.doneOn).toEqual(["2026-12-17", "2026-12-18"]);

        await habits.toggle(habits.items[0] as Habit, "2026-12-17");

        expect(calls.at(-1)?.method).toBe("DELETE");
        expect(habits.items[0]?.doneOn).toEqual(["2026-12-18"]);
    });
});
