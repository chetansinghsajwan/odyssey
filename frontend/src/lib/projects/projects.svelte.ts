import type { Client } from "openapi-fetch";
import { staleMessage } from "../api/errors";
import { type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";

/** A body of work that tasks, transactions and time can belong to. */
export type Project = components["schemas"]["Project"];

/** The fields a client sends to create a project or replace one. */
export type ProjectInput = components["schemas"]["ProjectInput"];

/** Whether a project is being worked on or put away. */
export type ProjectStatus = components["schemas"]["ProjectStatus"];

/** Where a load is: `idle` before it starts, `ready` once the data is here. */
export type LoadState = "idle" | "loading" | "ready" | "failed";

/**
 * Returns the fields of a project as the input that replaces it. It carries the project's
 * `updatedAt` as `expectedUpdatedAt`, so the server refuses the change when someone else changed
 * the project. The string is sent back as it came, never through a Date.
 */
export function toInput(project: Project): ProjectInput {
    return {
        name: project.name,
        description: project.description,
        status: project.status,
        startsOn: project.startsOn,
        endsOn: project.endsOn,
        ownerId: project.ownerId,
        colorIndex: project.colorIndex,
        parentId: project.parentId,
        expectedUpdatedAt: project.updatedAt,
    };
}

/**
 * The projects of the signed-in user's workspace and the actions on them. Components read the
 * lists and call the methods. Every action returns an outcome, and a component shows its message
 * where the user is working.
 */
export class Projects {
    /** The projects, active ones first and then by name, as the server sends them. */
    items = $state<Project[]>([]);

    /** Where loading is. */
    state = $state<LoadState>("idle");

    /** The message about a failed load, or null. */
    message = $state<string | null>(null);

    /** The projects by ID. */
    byId = $derived(
        new Map(this.items.map((project) => [project.id, project])),
    );

    /** The projects being worked on. */
    active = $derived(
        this.items.filter((project) => project.status === "active"),
    );

    /** The projects put away. */
    archived = $derived(
        this.items.filter((project) => project.status === "archived"),
    );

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

    /** Loads the projects of the last workspace again, after a failed load. */
    async retry(): Promise<void> {
        if (this.#workspaceId !== null) {
            await this.load(this.#workspaceId);
        }
    }

    /** Loads the projects of a workspace. */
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

    /** Reads the projects again, keeping the old list on screen and keeping it when the read fails. */
    async reload(): Promise<void> {
        if (this.#workspaceId === null) {
            return;
        }

        const request = ++this.#loads;
        const answer = await this.#list(this.#workspaceId);

        if (request !== this.#loads || !answer.ok) {
            return;
        }

        this.items = answer.data;
        this.state = "ready";
    }

    /** Adds a project. */
    async create(input: ProjectInput): Promise<Outcome<Project>> {
        const answer = await send(() =>
            this.#client.POST("/workspaces/{workspaceId}/projects", {
                params: { path: { workspaceId: this.#workspace() } },
                body: input,
            }),
        );

        if (answer.ok) {
            await this.reload();
        }

        return answer;
    }

    /**
     * Replaces all fields of a project. When the server says it was changed elsewhere, the list is
     * read again and the answer carries the changed-elsewhere message.
     */
    async update(id: string, input: ProjectInput): Promise<Outcome<Project>> {
        const answer = await send(() =>
            this.#client.PUT("/workspaces/{workspaceId}/projects/{projectId}", {
                params: {
                    path: { workspaceId: this.#workspace(), projectId: id },
                },
                body: input,
            }),
        );

        if (answer.ok) {
            // The order depends on the status and the name, so the list is read again.
            await this.reload();

            return answer;
        }

        if (answer.status === 409 && input.expectedUpdatedAt) {
            await this.reload();

            return { ok: false, message: staleMessage };
        }

        return answer;
    }

    /** Removes a project. Its tasks and transactions stay, without a project. */
    async delete(id: string): Promise<Outcome<null>> {
        const answer = await sendEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/projects/{projectId}",
                {
                    params: {
                        path: { workspaceId: this.#workspace(), projectId: id },
                    },
                },
            ),
        );

        if (answer.ok) {
            this.items = this.items.filter((project) => project.id !== id);
        }

        return answer;
    }

    /** Asks the server for the projects of a workspace. */
    #list(workspaceId: string): Promise<Outcome<Project[]>> {
        return send(() =>
            this.#client.GET("/workspaces/{workspaceId}/projects", {
                params: { path: { workspaceId } },
            }),
        );
    }

    /** Returns the workspace ID, or throws when it is not set, which is a bug in the caller. */
    #workspace(): string {
        if (this.#workspaceId === null) {
            throw new Error("the projects are not loaded yet");
        }

        return this.#workspaceId;
    }
}
