import type { Client } from "openapi-fetch";
import { type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";

/** How the user felt at a point in time. */
export type MoodEntry = components["schemas"]["MoodEntry"];

/** The fields a client sends to log a mood. */
export type MoodEntryInput = components["schemas"]["MoodEntryInput"];

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/** How many days back the store loads. */
export const windowDays = 60;

/** The names of the five mood levels, from the worst to the best. */
export const levelNames = ["Awful", "Bad", "Okay", "Good", "Great"] as const;

/**
 * The signed-in user's mood log and the actions on it. The page reads the list and calls the
 * methods. Every action returns an outcome, and the page shows its message where the user is
 * working.
 */
export class Mood {
    /** The entries of the last days, the newest first, as the server sends them. */
    items = $state<MoodEntry[]>([]);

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

    /** Loads the mood entries of a workspace. */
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

    /** Logs a mood. */
    async create(input: MoodEntryInput): Promise<Outcome<MoodEntry>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/mood", {
                params: { path: { workspaceId: this.#workspace() } },
                body: input,
            }),
        );

        if (answer.ok) {
            this.items = [answer.data, ...this.items].sort((a, b) =>
                b.loggedAt.localeCompare(a.loggedAt),
            );
        }

        return answer;
    }

    /** Removes an entry. */
    async delete(id: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/mood/{entryId}", {
                params: {
                    path: { workspaceId: this.#workspace(), entryId: id },
                },
            }),
        );

        if (answer.ok) {
            this.items = this.items.filter((entry) => entry.id !== id);
        }

        return answer;
    }

    /** Asks the server for the entries of the last days. */
    #list(workspaceId: string): Promise<Outcome<MoodEntry[]>> {
        const from = new Date();
        from.setDate(from.getDate() - windowDays);

        return send(() =>
            this.#client.GET("/workspaces/{workspaceId}/mood", {
                params: {
                    path: { workspaceId },
                    query: { from: from.toISOString() },
                },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.#workspaceId === null) {
            throw new Error("the mood log is not loaded yet");
        }

        return this.#workspaceId;
    }
}
