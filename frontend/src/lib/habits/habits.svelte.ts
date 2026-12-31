import { addDays, type IsoDate, todayDate } from "@odyssey/mochi/dates.ts";
import type { Client } from "openapi-fetch";
import { type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";

/** A daily habit and the days it was done in the loaded window. */
export type Habit = components["schemas"]["Habit"];

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/** How many days back the store loads, which is as far as a streak can be counted. */
export const windowDays = 60;

/**
 * The signed-in user's habits and the actions on them. The page reads the list and calls the
 * methods. Every action returns an outcome, and the page shows its message where the user is
 * working.
 */
export class Habits {
    /** The habits, oldest first, as the server sends them. */
    items = $state<Habit[]>([]);

    /** Where loading is. */
    state = $state<LoadState>("idle");

    /** The message about a failed load, or null. */
    message = $state<string | null>(null);

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** The workspace the calls are for, or null before it is known. */
    #workspaceId: string | null = null;

    /** Counts the loads, so an answer that arrives after a newer load or a reset is dropped. */
    #loads = 0;

    /** Creates a store that talks to the API through the client. */
    constructor(client: Client<paths>) {
        this.#client = client;
    }

    /** Forgets everything, for when the user signs out. */
    reset(): void {
        this.#loads++;
        this.#workspaceId = null;
        this.items = [];
        this.state = "idle";
        this.message = null;
    }

    /** Loads the habits of the last workspace again, after a failed load. */
    async retry(): Promise<void> {
        if (this.#workspaceId !== null) {
            await this.load(this.#workspaceId);
        }
    }

    /** Loads the habits of a workspace. */
    async load(workspaceId: string): Promise<void> {
        const request = ++this.#loads;

        this.#workspaceId = workspaceId;
        this.state = "loading";
        this.message = null;

        const answer = await this.#list(workspaceId);

        if (request !== this.#loads) {
            return;
        }

        if (!answer.ok) {
            this.state = "failed";
            this.message = answer.message;

            return;
        }

        this.items = answer.data;
        this.state = "ready";
    }

    /** Adds a habit. */
    async create(name: string): Promise<Outcome<Habit>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/habits", {
                params: { path: { workspaceId: this.#workspace() } },
                body: { name },
            }),
        );

        if (answer.ok) {
            this.items = [...this.items, answer.data];
        }

        return answer;
    }

    /** Changes the name of a habit. */
    async rename(id: string, name: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.PUT("/workspaces/{workspaceId}/habits/{habitId}", {
                params: {
                    path: { workspaceId: this.#workspace(), habitId: id },
                },
                body: { name },
            }),
        );

        if (answer.ok) {
            this.items = this.items.map((habit) =>
                habit.id === id ? { ...habit, name: name.trim() } : habit,
            );
        }

        return answer;
    }

    /** Removes a habit. */
    async delete(id: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/habits/{habitId}", {
                params: {
                    path: { workspaceId: this.#workspace(), habitId: id },
                },
            }),
        );

        if (answer.ok) {
            this.items = this.items.filter((habit) => habit.id !== id);
        }

        return answer;
    }

    /** Marks a habit as done on a day, or removes the mark when it was done. */
    async toggle(habit: Habit, day: IsoDate): Promise<Outcome<null>> {
        const wasDone = habit.doneOn.includes(day);
        const params = {
            path: {
                workspaceId: this.#workspace(),
                habitId: habit.id,
                day,
            },
        };
        const path = "/workspaces/{workspaceId}/habits/{habitId}/days/{day}";

        const answer = await sendEmpty(() =>
            wasDone
                ? this.#client.DELETE(path, { params })
                : this.#client.PUT(path, { params }),
        );

        if (answer.ok) {
            this.items = this.items.map((entry) =>
                entry.id === habit.id
                    ? {
                          ...entry,
                          doneOn: wasDone
                              ? entry.doneOn.filter((done) => done !== day)
                              : [...entry.doneOn, day].sort(),
                      }
                    : entry,
            );
        }

        return answer;
    }

    /** Asks the server for the habits and their done days in the window. */
    #list(workspaceId: string): Promise<Outcome<Habit[]>> {
        const today = todayDate();

        return send(() =>
            this.#client.GET("/workspaces/{workspaceId}/habits", {
                params: {
                    path: { workspaceId },
                    query: { from: addDays(today, 1 - windowDays), to: today },
                },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.#workspaceId === null) {
            throw new Error("the habits are not loaded yet");
        }

        return this.#workspaceId;
    }
}
