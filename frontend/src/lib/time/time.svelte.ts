import type { Client } from "openapi-fetch";
import { type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";

/** One stretch of tracked time, or a running timer. */
export type TimeEntry = components["schemas"]["TimeEntry"];

/** The fields a client sends to add a finished entry or replace one. */
export type TimeEntryInput = components["schemas"]["TimeEntryInput"];

/** The fields a client sends to start a timer. */
export type TimerStart = components["schemas"]["TimerStart"];

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/**
 * The signed-in user's tracked time of their workspace, the timer and the actions on them. The
 * page reads the list and calls the methods. Every action returns an outcome, and the page shows
 * its message where the user is working.
 */
export class Time {
    /** The entries, the newest first, as the server sends them. */
    items = $state<TimeEntry[]>([]);

    /** Where loading is. */
    state = $state<LoadState>("idle");

    /** The message about a failed load, or null. */
    message = $state<string | null>(null);

    /** The running timers, paused or not, the newest first. */
    readonly timers = $derived(this.items.filter((entry) => entry.isRunning));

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

    /** Loads the time entries of the last workspace again, after a failed load. */
    async retry(): Promise<void> {
        if (this.#workspaceId !== null) {
            await this.load(this.#workspaceId);
        }
    }

    /** Loads the entries of a workspace. */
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

    /** Starts a timer. Timers that already run keep running. */
    async start(input: TimerStart): Promise<Outcome<TimeEntry>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/time/start", {
                params: { path: { workspaceId: this.#workspace() } },
                body: input,
            }),
        );

        if (answer.ok) {
            await this.#reload();
        }

        return answer;
    }

    /** Stops a running timer, paused or not. */
    stop(id: string): Promise<Outcome<TimeEntry>> {
        return this.#changeTimer(
            "/workspaces/{workspaceId}/time/{entryId}/stop",
            id,
        );
    }

    /** Pauses a running timer. */
    pause(id: string): Promise<Outcome<TimeEntry>> {
        return this.#changeTimer(
            "/workspaces/{workspaceId}/time/{entryId}/pause",
            id,
        );
    }

    /** Resumes a paused timer. */
    resume(id: string): Promise<Outcome<TimeEntry>> {
        return this.#changeTimer(
            "/workspaces/{workspaceId}/time/{entryId}/resume",
            id,
        );
    }

    /** Sends a stop, pause or resume of a timer, then reads the list again. */
    async #changeTimer(
        path:
            | "/workspaces/{workspaceId}/time/{entryId}/stop"
            | "/workspaces/{workspaceId}/time/{entryId}/pause"
            | "/workspaces/{workspaceId}/time/{entryId}/resume",
        id: string,
    ): Promise<Outcome<TimeEntry>> {
        const answer = await send(() =>
            this.#client.POST(path, {
                params: {
                    path: { workspaceId: this.#workspace(), entryId: id },
                },
            }),
        );

        // A conflict means the timer changed elsewhere, so the list is read again either way.
        await this.#reload();

        return answer;
    }

    /** Adds a finished entry. */
    async create(input: TimeEntryInput): Promise<Outcome<TimeEntry>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/time", {
                params: { path: { workspaceId: this.#workspace() } },
                body: input,
            }),
        );

        if (answer.ok) {
            await this.#reload();
        }

        return answer;
    }

    /** Replaces the fields of a finished entry. */
    async update(
        id: string,
        input: TimeEntryInput,
    ): Promise<Outcome<TimeEntry>> {
        const answer = await send(() =>
            this.#client.PUT("/workspaces/{workspaceId}/time/{entryId}", {
                params: {
                    path: { workspaceId: this.#workspace(), entryId: id },
                },
                body: input,
            }),
        );

        if (answer.ok) {
            // A new start moves the entry in the order, so the list is read again.
            await this.#reload();
        }

        return answer;
    }

    /** Removes an entry. */
    async delete(id: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/time/{entryId}", {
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

    /** Reads the entries again, keeping the old list on screen when the read fails. */
    async #reload(): Promise<void> {
        const request = ++this.#loads;
        const answer = await this.#list(this.#workspace());

        if (request !== this.#loads || !answer.ok) {
            return;
        }

        this.items = answer.data;
    }

    /** Asks the server for the entries of a workspace. */
    #list(workspaceId: string): Promise<Outcome<TimeEntry[]>> {
        return send(() =>
            this.#client.GET("/workspaces/{workspaceId}/time", {
                params: { path: { workspaceId } },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.#workspaceId === null) {
            throw new Error("the time entries are not loaded yet");
        }

        return this.#workspaceId;
    }
}
