import type { Client } from "openapi-fetch";
import { type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";

/** One journal entry, at a point in time. */
export type Note = components["schemas"]["Note"];

/** The fields a client sends to write a note or replace one. */
export type NoteInput = components["schemas"]["NoteInput"];

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/**
 * The signed-in user's notes of their workspace and the actions on them. The page reads the list
 * and calls the methods. Every action returns an outcome, and the page shows its message where the
 * user is working.
 */
export class Notes {
    /** The notes, the newest first, as the server sends them. */
    items = $state<Note[]>([]);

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

    /** Loads the notes of the last workspace again, after a failed load. */
    async retry(): Promise<void> {
        if (this.#workspaceId !== null) {
            await this.load(this.#workspaceId);
        }
    }

    /** Loads the notes of a workspace. */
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

    /** Writes a note. */
    async create(input: NoteInput): Promise<Outcome<Note>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/notes", {
                params: { path: { workspaceId: this.#workspace() } },
                body: input,
            }),
        );

        if (answer.ok) {
            await this.#reload();
        }

        return answer;
    }

    /** Replaces the text and time of a note. */
    async update(id: string, input: NoteInput): Promise<Outcome<Note>> {
        const answer = await send(() =>
            this.#client.PUT("/workspaces/{workspaceId}/notes/{noteId}", {
                params: {
                    path: { workspaceId: this.#workspace(), noteId: id },
                },
                body: input,
            }),
        );

        if (answer.ok) {
            // A new time moves the note in the order, so the list is read again.
            await this.#reload();
        }

        return answer;
    }

    /** Removes a note. */
    async delete(id: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/notes/{noteId}", {
                params: {
                    path: { workspaceId: this.#workspace(), noteId: id },
                },
            }),
        );

        if (answer.ok) {
            this.items = this.items.filter((note) => note.id !== id);
        }

        return answer;
    }

    /** Reads the notes again, keeping the old list on screen when the read fails. */
    async #reload(): Promise<void> {
        const request = ++this.#loads;
        const answer = await this.#list(this.#workspace());

        if (request !== this.#loads || !answer.ok) {
            return;
        }

        this.items = answer.data;
    }

    /** Asks the server for the notes of a workspace. */
    #list(workspaceId: string): Promise<Outcome<Note[]>> {
        return send(() =>
            this.#client.GET("/workspaces/{workspaceId}/notes", {
                params: { path: { workspaceId } },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.#workspaceId === null) {
            throw new Error("the notes are not loaded yet");
        }

        return this.#workspaceId;
    }
}
