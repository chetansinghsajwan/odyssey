import type { Client } from "openapi-fetch";
import type { components, paths } from "../api/schema";

/** A comment on a task, with the display name of its author. */
export type Comment = components["schemas"]["Comment"];

/** The most characters a comment can have. The server refuses more. */
export const maxCommentLength = 4000;

/** The message shown when a request fails before the server answers. */
const unreachableMessage =
    "Could not reach the server. Check your connection and try again.";

/** The shape of an API answer: the body on success, or an error with a message. */
type Answer<T> = {
    data?: T;
    error?: components["schemas"]["Error"];
    response: Response;
};

/**
 * Checks a comment's text before it is sent. It returns the message to show, or null when the text
 * is fine. The server checks the same rules, so this only saves a round trip.
 */
export function commentProblem(body: string): string | null {
    const text = body.trim();

    if (text === "") {
        return "Write something first.";
    }

    if (text.length > maxCommentLength) {
        return `A comment can have at most ${maxCommentLength} characters.`;
    }

    return null;
}

/**
 * The comments on one task and the actions on them. Call `load` with a task, then read `comments`.
 * Every action returns whether it worked, and a failure shows in `message`. Actions never throw.
 */
export class TaskComments {
    /** The comments of the loaded task, oldest first. */
    comments = $state<Comment[]>([]);

    /** Where loading is: `idle` before it starts, `ready` once the comments are here. */
    state = $state<"idle" | "loading" | "ready" | "failed">("idle");

    /** The message about the last failed load or action, or null. */
    message = $state<string | null>(null);

    /** True while a comment is being added, changed or removed. */
    busy = $state(false);

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** Returns the ID of the workspace the task is in, or null when it is not loaded yet. */
    readonly #workspaceId: () => string | null;

    /** The task whose comments are shown, or null before `load`. */
    #taskId: string | null = null;

    /** Counts loads, so an answer that arrives after a newer load started is dropped. */
    #loads = 0;

    /** Creates a store that talks to the API through the client. */
    constructor(client: Client<paths>, workspaceId: () => string | null) {
        this.#client = client;
        this.#workspaceId = workspaceId;
    }

    /** Loads the comments of a task, and forgets those of the task shown before. */
    async load(taskId: string): Promise<void> {
        const load = ++this.#loads;

        if (taskId !== this.#taskId) {
            this.comments = [];
        }

        this.#taskId = taskId;
        this.state = "loading";
        this.message = null;

        const answer = await this.#run(() =>
            this.#client.GET(
                "/workspaces/{workspaceId}/tasks/{taskId}/comments",
                { params: { path: this.#path() } },
            ),
        );

        // A newer load started, perhaps for another task, so this answer is out of date.
        if (load !== this.#loads) {
            return;
        }

        if (answer === null) {
            this.state = "failed";

            return;
        }

        this.comments = answer;
        this.state = "ready";
    }

    /** Adds a comment by the signed-in user. It returns false when it fails. */
    async add(body: string): Promise<boolean> {
        const problem = commentProblem(body);
        if (problem) {
            this.message = problem;

            return false;
        }

        const taskId = this.#taskId;
        const comment = await this.#busyWhile(() =>
            this.#run(() =>
                this.#client.POST(
                    "/workspaces/{workspaceId}/tasks/{taskId}/comments",
                    { params: { path: this.#path() }, body: { body } },
                ),
            ),
        );

        if (!comment) {
            return false;
        }

        if (taskId === this.#taskId) {
            this.comments = [...this.comments, comment];
        }

        return true;
    }

    /** Changes the text of a comment. It returns false when it fails. */
    async edit(commentId: string, body: string): Promise<boolean> {
        const problem = commentProblem(body);
        if (problem) {
            this.message = problem;

            return false;
        }

        const comment = await this.#busyWhile(() =>
            this.#run(() =>
                this.#client.PUT(
                    "/workspaces/{workspaceId}/tasks/{taskId}/comments/{commentId}",
                    {
                        params: { path: { ...this.#path(), commentId } },
                        body: { body },
                    },
                ),
            ),
        );

        if (!comment) {
            return false;
        }

        this.comments = this.comments.map((existing) =>
            existing.id === commentId ? comment : existing,
        );

        return true;
    }

    /** Removes a comment. It returns false when it fails. */
    async remove(commentId: string): Promise<boolean> {
        const done = await this.#busyWhile(() =>
            this.#runEmpty(() =>
                this.#client.DELETE(
                    "/workspaces/{workspaceId}/tasks/{taskId}/comments/{commentId}",
                    { params: { path: { ...this.#path(), commentId } } },
                ),
            ),
        );

        if (done) {
            this.comments = this.comments.filter(
                (existing) => existing.id !== commentId,
            );
        }

        return done;
    }

    /** Forgets everything, for when the user signs out. */
    reset(): void {
        this.#loads++;
        this.#taskId = null;
        this.comments = [];
        this.state = "idle";
        this.message = null;
        this.busy = false;
    }

    /** Returns the path parameters of the loaded task, or throws when none is loaded (a bug). */
    #path(): { workspaceId: string; taskId: string } {
        const workspaceId = this.#workspaceId();

        if (workspaceId === null || this.#taskId === null) {
            throw new Error("the comments are not loaded for a task yet");
        }

        return { workspaceId, taskId: this.#taskId };
    }

    /** Runs a change: it clears the message and marks the store busy until the change ends. */
    async #busyWhile<T>(change: () => Promise<T>): Promise<T> {
        this.busy = true;
        this.message = null;

        try {
            return await change();
        } finally {
            this.busy = false;
        }
    }

    /** Sends a request and returns its body, or null after putting the failure in `message`. */
    async #run<T>(request: () => Promise<Answer<T>>): Promise<T | null> {
        try {
            const { data, error, response } = await request();

            if (data !== undefined) {
                return data;
            }

            this.message = failureMessage(error, response);

            return null;
        } catch (error) {
            console.error("the comments request failed", error);
            this.message = unreachableMessage;

            return null;
        }
    }

    /** Sends a request whose success has no body, and tells whether it worked. */
    async #runEmpty(request: () => Promise<Answer<unknown>>): Promise<boolean> {
        try {
            const { error, response } = await request();

            if (response.ok) {
                return true;
            }

            this.message = failureMessage(error, response);

            return false;
        } catch (error) {
            console.error("the comments request failed", error);
            this.message = unreachableMessage;

            return false;
        }
    }
}

/** Returns the server's message for a failed answer, or a plain one when it sent none. */
function failureMessage(
    error: components["schemas"]["Error"] | undefined,
    response: Response,
): string {
    return (
        error?.message ?? `The server answered ${response.status}. Try again.`
    );
}
