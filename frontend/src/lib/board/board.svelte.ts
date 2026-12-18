import type { Client } from "openapi-fetch";
import { staleMessage, unreachableMessage } from "../api/errors";
import { type Answer, type Outcome, send, sendEmpty } from "../api/request";
import type { components, paths } from "../api/schema";
import { displayCurrency } from "../finance/currency.svelte";
import { log } from "../log/current";
import { findTagByName, splitTitleTags } from "../tasks/tags";

/** A board column, such as "In progress". */
export type Status = components["schemas"]["Status"];

/** Which stage of work a status stands for: not started, under way or finished. */
export type StatusCategory = components["schemas"]["StatusCategory"];

/** How urgent a task is. */
export type Priority = components["schemas"]["Priority"];

/** How two tasks are tied: which end of one waits for which end of the other. */
export type DependencyType = components["schemas"]["DependencyType"];

/** A piece of work. */
export type Task = components["schemas"]["Task"];

/** The fields a client sends to create a task or replace one. */
export type TaskInput = components["schemas"]["TaskInput"];

/** The fields a bulk edit changes in every picked task. */
export type BulkTaskChanges = components["schemas"]["BulkTaskChanges"];

/** A label on tasks. */
export type Tag = components["schemas"]["Tag"];

/** One task waiting for another. */
export type Dependency = components["schemas"]["Dependency"];

/** The fields a client sends to create a dependency. */
export type DependencyInput = components["schemas"]["DependencyInput"];

/** A space that owns tasks. */
export type Workspace = components["schemas"]["Workspace"];

/**
 * Returns the fields of a task as the input that replaces it. It carries the task's `updatedAt`
 * as `expectedUpdatedAt`, so the server refuses the change when someone else changed the task.
 */
export function toInput(task: Task): TaskInput {
    return {
        parentId: task.parentId,
        projectId: task.projectId,
        title: task.title,
        description: task.description,
        assigneeId: task.assigneeId,
        statusId: task.statusId,
        priority: task.priority,
        startsAt: task.startsAt,
        endsAt: task.endsAt,
        durationHours: task.durationHours,
        isEndPinned: task.isEndPinned,
        tagIds: task.tagIds,
        expectedUpdatedAt: task.updatedAt,
    };
}

/**
 * The planning data of the signed-in user's workspace and the actions on it. Components read the
 * lists and call the methods; every method shows its failure in `message` and does not throw.
 */
export class Board {
    /** The workspace being shown, or null before it loads. */
    workspace = $state<Workspace | null>(null);

    /** The board columns, in order. */
    statuses = $state<Status[]>([]);

    /** Every task of the workspace, oldest first. */
    tasks = $state<Task[]>([]);

    /** The tags of the workspace. */
    tags = $state<Tag[]>([]);

    /** The dependencies between tasks. */
    dependencies = $state<Dependency[]>([]);

    /** Where loading is: `idle` before it starts, `ready` once the data is here. */
    state = $state<"idle" | "loading" | "ready" | "failed">("idle");

    /** The message about the last failed action, or null. */
    message = $state<string | null>(null);

    /** The IDs of the tasks shown before the server has confirmed them. */
    pendingTaskIds = $state<string[]>([]);

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** Counts the reads, so an answer that arrives after a newer read or a reset is dropped. */
    #latest = 0;

    /** Creates a board that talks to the API through the client. */
    constructor(client: Client<paths>) {
        this.#client = client;
    }

    /** The ISO 4217 code of the workspace's currency, which new accounts and budgets start with. */
    get currencyCode(): string {
        return this.workspace?.currencyCode ?? displayCurrency.code;
    }

    /** Returns the top-level tasks in a status, which are the cards of its column. */
    cardsIn(statusId: string): Task[] {
        return this.tasks.filter(
            (task) => task.statusId === statusId && !task.parentId,
        );
    }

    /** Returns the direct subtasks of a task. */
    subtasksOf(taskId: string): Task[] {
        return this.tasks.filter((task) => task.parentId === taskId);
    }

    /** Tells whether the task is still on its way to the server, so it cannot be opened or moved yet. */
    isPending(taskId: string): boolean {
        return this.pendingTaskIds.includes(taskId);
    }

    /** Returns a task by its ID, or undefined. */
    taskById(taskId: string): Task | undefined {
        return this.tasks.find((task) => task.id === taskId);
    }

    /** Forgets everything, for when the user signs out. */
    reset(): void {
        this.#latest++;
        this.workspace = null;
        this.statuses = [];
        this.tasks = [];
        this.pendingTaskIds = [];
        this.tags = [];
        this.dependencies = [];
        this.state = "idle";
        this.message = null;
    }

    /** Loads the user's personal workspace and everything in it. */
    async load(): Promise<void> {
        const request = ++this.#latest;

        this.state = "loading";
        this.message = null;

        try {
            await this.#read(request);
        } catch (error) {
            if (request !== this.#latest) {
                return;
            }

            log.error("could not load the board", error);
            this.state = "failed";
            this.message = unreachableMessage;
        }
    }

    /**
     * Reads everything again without leaving the `ready` state, so the views stay on screen and
     * an open form keeps what was typed. A failure shows in `message` and keeps the old lists.
     */
    async reload(): Promise<void> {
        const request = ++this.#latest;

        try {
            await this.#read(request);
        } catch (error) {
            if (request !== this.#latest) {
                return;
            }

            log.error("could not reload the board", error);
            this.message = unreachableMessage;
        }
    }

    /**
     * Fetches the workspace and its lists and stores them, and the board is `ready`. It throws
     * when any part fails. It stores nothing when a newer read or a reset overtook this one.
     */
    async #read(request: number): Promise<void> {
        const workspaces = await this.#client.GET("/workspaces");

        if (request !== this.#latest) {
            return;
        }

        const workspace = workspaces.data?.[0];

        if (!workspace) {
            throw new Error(
                workspaces.error?.message ?? "the user has no workspace",
            );
        }

        const path = { params: { path: { workspaceId: workspace.id } } };

        const [statuses, tasks, tags, dependencies] = await Promise.all([
            this.#client.GET("/workspaces/{workspaceId}/statuses", path),
            this.#client.GET("/workspaces/{workspaceId}/tasks", path),
            this.#client.GET("/workspaces/{workspaceId}/tags", path),
            this.#client.GET("/workspaces/{workspaceId}/dependencies", path),
        ]);

        if (request !== this.#latest) {
            return;
        }

        if (!statuses.data || !tasks.data || !tags.data || !dependencies.data) {
            throw new Error("the workspace could not be read");
        }

        this.workspace = workspace;
        displayCurrency.code = workspace.currencyCode;
        this.statuses = statuses.data;
        this.tasks = tasks.data;
        this.tags = tags.data;
        this.dependencies = dependencies.data;
        this.state = "ready";
    }

    /**
     * Changes the workspace's default currency. It returns null on success, or the message to
     * show. No existing account or budget changes: the default is for new ones and for totals.
     */
    async setCurrency(currencyCode: string): Promise<string | null> {
        const answer = await send(() =>
            this.#client.PATCH("/workspaces/{workspaceId}", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: { currencyCode },
            }),
        );

        if (!answer.ok) {
            return answer.message;
        }

        this.workspace = answer.data;
        displayCurrency.code = answer.data.currencyCode;

        return null;
    }

    /**
     * Adds a task. The task shows at once, marked as pending, and is replaced by the server's
     * answer. It returns the new task, or null when it fails, and then the pending one goes away.
     * A `#name` in the title is a tag: it leaves the title and joins the task, and a name that is
     * new becomes a new tag.
     */
    async createTask(typed: TaskInput): Promise<Task | null> {
        const { title, tagNames } = splitTitleTags(typed.title);
        const input: TaskInput = { ...typed, title };
        const now = new Date().toISOString();
        const pending: Task = {
            id: `pending-${crypto.randomUUID()}`,
            parentId: input.parentId,
            projectId: input.projectId,
            title: input.title,
            description: input.description ?? "",
            assigneeId: input.assigneeId,
            statusId: input.statusId,
            priority: input.priority ?? "none",
            startsAt: input.startsAt,
            endsAt: input.endsAt,
            durationHours: input.durationHours,
            isEndPinned: input.isEndPinned ?? false,
            tagIds: input.tagIds ?? [],
            createdAt: now,
            updatedAt: now,
        };

        this.tasks = [...this.tasks, pending];
        this.pendingTaskIds = [...this.pendingTaskIds, pending.id];

        const tagIds = await this.#tagIdsFor(tagNames);

        if (tagIds === null) {
            this.#dropPending(pending.id);

            return null;
        }

        input.tagIds = [...new Set([...(input.tagIds ?? []), ...tagIds])];

        const task = await this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/tasks", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: input,
            }),
        );

        this.#dropPending(pending.id);

        // A reload may have brought the task in while the create was on its way.
        const others = this.tasks;

        if (!task) {
            return null;
        }

        this.tasks = others.some((existing) => existing.id === task.id)
            ? others.map((existing) =>
                  existing.id === task.id ? task : existing,
              )
            : [...others, task];

        return task;
    }

    /** Takes a pending task off the board, once the server has answered or the create failed. */
    #dropPending(taskId: string): void {
        this.pendingTaskIds = this.pendingTaskIds.filter((id) => id !== taskId);
        this.tasks = this.tasks.filter((task) => task.id !== taskId);
    }

    /**
     * Returns the IDs of the tags with the names, creating the ones that do not exist. It returns
     * null when a tag cannot be created, and `message` says why.
     */
    async #tagIdsFor(names: string[]): Promise<string[] | null> {
        const ids: string[] = [];

        for (const name of names) {
            const tag =
                findTagByName(this.tags, name) ?? (await this.createTag(name));

            if (!tag) {
                return null;
            }

            ids.push(tag.id);
        }

        return ids;
    }

    /**
     * Replaces all of a task's fields. It returns the changed task, or null when it fails. When
     * the server says the task was changed elsewhere, the board is read again before it returns.
     */
    async saveTask(taskId: string, input: TaskInput): Promise<Task | null> {
        this.message = null;

        const answer = this.#note(
            await send(() =>
                this.#client.PUT("/workspaces/{workspaceId}/tasks/{taskId}", {
                    params: {
                        path: { workspaceId: this.#workspaceId(), taskId },
                    },
                    body: input,
                }),
            ),
        );

        if (!answer.ok) {
            if (answer.status === 409 && input.expectedUpdatedAt) {
                this.message = staleMessage;
                await this.reload();
            }

            return null;
        }

        this.tasks = this.tasks.map((existing) =>
            existing.id === taskId ? answer.data : existing,
        );

        return answer.data;
    }

    /** Moves a task to another status. */
    moveTask(task: Task, statusId: string): Promise<Task | null> {
        return this.saveTask(task.id, { ...toInput(task), statusId });
    }

    /** Removes a task and its subtasks, then reloads the lists they were part of. */
    async deleteTask(taskId: string): Promise<boolean> {
        const done = await this.#runEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/tasks/{taskId}", {
                params: { path: { workspaceId: this.#workspaceId(), taskId } },
            }),
        );

        if (done) {
            await this.reload();
        }

        return done;
    }

    /**
     * Changes the same fields of many tasks at once. It returns the changed tasks, or null when it
     * fails, in which case the server changed none of them.
     */
    async bulkUpdateTasks(
        ids: string[],
        changes: BulkTaskChanges,
    ): Promise<Task[] | null> {
        const changed = await this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/tasks/bulk-update", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: { ids, changes },
            }),
        );

        if (changed) {
            const byId = new Map(changed.map((task) => [task.id, task]));

            this.tasks = this.tasks.map((task) => byId.get(task.id) ?? task);
        }

        return changed;
    }

    /** Removes many tasks with their subtasks at once. It reports whether it worked. */
    async bulkDeleteTasks(ids: string[]): Promise<boolean> {
        const done = await this.#runEmpty(() =>
            this.#client.POST("/workspaces/{workspaceId}/tasks/bulk-delete", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: { ids },
            }),
        );

        if (done) {
            await this.reload();
        }

        return done;
    }

    /** Adds a tag. It returns the new tag, or null when it fails. */
    async createTag(name: string): Promise<Tag | null> {
        const tag = await this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/tags", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: { name },
            }),
        );

        if (tag) {
            this.tags = [...this.tags, tag];
        }

        return tag;
    }

    /**
     * Renames a tag and sets its color, which is left out for the default tag color. It returns
     * the changed tag, or null when it fails.
     */
    async updateTag(
        tagId: string,
        input: { name: string; color?: string },
    ): Promise<Tag | null> {
        const tag = await this.#run(() =>
            this.#client.PUT("/workspaces/{workspaceId}/tags/{tagId}", {
                params: { path: { workspaceId: this.#workspaceId(), tagId } },
                body: input,
            }),
        );

        if (tag) {
            this.tags = this.tags
                .map((existing) => (existing.id === tag.id ? tag : existing))
                .sort((a, b) => a.name.localeCompare(b.name));
        }

        return tag;
    }

    /** Removes a tag from the workspace and from every task that carries it. */
    async deleteTag(tagId: string): Promise<boolean> {
        const done = await this.#runEmpty(() =>
            this.#client.DELETE("/workspaces/{workspaceId}/tags/{tagId}", {
                params: { path: { workspaceId: this.#workspaceId(), tagId } },
            }),
        );

        if (done) {
            this.tags = this.tags.filter((tag) => tag.id !== tagId);
            this.tasks = this.tasks.map((task) =>
                task.tagIds.includes(tagId)
                    ? {
                          ...task,
                          tagIds: task.tagIds.filter((id) => id !== tagId),
                      }
                    : task,
            );
        }

        return done;
    }

    /** Makes one task wait for another. It returns the dependency, or null when it fails. */
    async addDependency(input: DependencyInput): Promise<Dependency | null> {
        const dependency = await this.#run(() =>
            this.#client.POST("/workspaces/{workspaceId}/dependencies", {
                params: { path: { workspaceId: this.#workspaceId() } },
                body: input,
            }),
        );

        if (dependency) {
            this.dependencies = [...this.dependencies, dependency];
        }

        return dependency;
    }

    /** Removes a dependency. */
    async removeDependency(dependencyId: string): Promise<boolean> {
        const done = await this.#runEmpty(() =>
            this.#client.DELETE(
                "/workspaces/{workspaceId}/dependencies/{dependencyId}",
                {
                    params: {
                        path: {
                            workspaceId: this.#workspaceId(),
                            dependencyId,
                        },
                    },
                },
            ),
        );

        if (done) {
            this.dependencies = this.dependencies.filter(
                (dependency) => dependency.id !== dependencyId,
            );
        }

        return done;
    }

    /** Returns the loaded workspace's ID. Actions only run after the board has loaded. */
    #workspaceId(): string {
        if (!this.workspace) {
            throw new Error(
                "the board has no workspace: load it before acting on it",
            );
        }

        return this.workspace.id;
    }

    /** Runs a request that answers with a body, and returns the body or null on failure. */
    async #run<T>(request: () => Promise<Answer<T>>): Promise<T | null> {
        this.message = null;

        const answer = this.#note(await send(request));

        return answer.ok ? answer.data : null;
    }

    /** Runs a request that answers with no body, and reports whether it worked. */
    async #runEmpty(request: () => Promise<Answer<unknown>>): Promise<boolean> {
        this.message = null;

        return this.#note(await sendEmpty(request)).ok;
    }

    /** Puts the message of a failed outcome in `message`, and returns the outcome. */
    #note<T>(answer: Outcome<T>): Outcome<T> {
        if (!answer.ok) {
            this.message = answer.message;
        }

        return answer;
    }
}
