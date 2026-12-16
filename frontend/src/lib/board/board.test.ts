import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { displayCurrency } from "../finance/currency.svelte";
import { Board, type Status, type Task, toInput } from "./board.svelte";

/** The workspace the fake server serves. */
const workspace = {
    id: "w1",
    name: "Personal",
    isPersonal: true,
    timeZone: "Asia/Kolkata",
    currencyCode: "INR",
};

/** The preset statuses the fake server serves. */
const statuses: Status[] = [
    { id: "s-todo", name: "To do", category: "to_do", position: 0 },
    { id: "s-done", name: "Done", category: "done", position: 1 },
];

/** Builds a task for the fake server. */
function makeTask(overrides: Partial<Task> = {}): Task {
    return {
        id: "t1",
        title: "Write the plan",
        description: "",
        statusId: "s-todo",
        priority: "none",
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

/** One request the fake server received. */
type Call = { method: string; path: string; body: unknown };

/** A reply to a request: a status and a JSON body. */
type Reply = { status: number; body?: unknown };

/**
 * Builds a board whose API client talks to a fake server that answers through `reply`. A request
 * waits for the promise `gate` returns for it first, so a test can hold requests back and let
 * them finish later.
 */
function makeBoard(
    reply: (call: Call) => Reply,
    gate?: (call: Call) => Promise<unknown> | undefined,
) {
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

        await gate?.(call);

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
        board: new Board(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

/** Answers the four reads a load makes, with the given tasks. */
function loadReply(tasks: Task[]): (call: Call) => Reply {
    return (call) => {
        if (call.path === "/workspaces")
            return { status: 200, body: [workspace] };
        if (call.path.endsWith("/statuses"))
            return { status: 200, body: statuses };
        if (call.path.endsWith("/tasks")) return { status: 200, body: tasks };
        return { status: 200, body: [] };
    };
}

describe("load", () => {
    test("reads the workspace, statuses, tasks, tags and dependencies", async () => {
        const { board } = makeBoard(loadReply([makeTask()]));

        await board.load();

        expect(board.state).toBe("ready");
        expect(board.workspace?.id).toBe("w1");
        expect(board.statuses).toHaveLength(2);
        expect(board.cardsIn("s-todo")).toHaveLength(1);
        expect(board.cardsIn("s-done")).toHaveLength(0);
    });

    test("reports a failure when the server cannot be reached", async () => {
        const board = new Board(
            createApiClient("http://api.test", async () => {
                throw new TypeError("network down");
            }),
        );

        await board.load();

        expect(board.state).toBe("failed");
        expect(board.message).toContain("Could not reach the server");
    });
});

describe("cards and subtasks", () => {
    test("show top-level tasks as cards and keep subtasks out of the columns", async () => {
        const parent = makeTask({ id: "p" });
        const child = makeTask({ id: "c", parentId: "p" });
        const { board } = makeBoard(loadReply([parent, child]));

        await board.load();

        expect(board.cardsIn("s-todo").map((task) => task.id)).toEqual(["p"]);
        expect(board.subtasksOf("p").map((task) => task.id)).toEqual(["c"]);
    });
});

describe("createTask and moveTask", () => {
    test("add the new task to the board", async () => {
        const created = makeTask({ id: "new", title: "Fresh" });
        const { board, calls } = makeBoard((call) =>
            call.method === "POST"
                ? { status: 201, body: created }
                : loadReply([])(call),
        );
        await board.load();

        const task = await board.createTask({
            title: "Fresh",
            statusId: "s-todo",
        });

        expect(task?.id).toBe("new");
        expect(board.tasks).toHaveLength(1);
        expect(calls.at(-1)).toMatchObject({
            method: "POST",
            path: "/workspaces/w1/tasks",
            body: { title: "Fresh", statusId: "s-todo" },
        });
    });

    test("move sends the whole task with the new status", async () => {
        const original = makeTask({ title: "Move me", priority: "high" });
        const { board, calls } = makeBoard((call) =>
            call.method === "PUT"
                ? { status: 200, body: { ...original, statusId: "s-done" } }
                : loadReply([original])(call),
        );
        await board.load();

        await board.moveTask(original, "s-done");

        expect(calls.at(-1)).toMatchObject({
            method: "PUT",
            path: "/workspaces/w1/tasks/t1",
            body: { title: "Move me", priority: "high", statusId: "s-done" },
        });
        expect(board.cardsIn("s-done")).toHaveLength(1);
        expect(board.cardsIn("s-todo")).toHaveLength(0);
    });

    test("show the server's message when it refuses", async () => {
        const { board } = makeBoard((call) =>
            call.method === "POST"
                ? { status: 400, body: { message: "The task needs a title." } }
                : loadReply([])(call),
        );
        await board.load();

        const task = await board.createTask({ title: "", statusId: "s-todo" });

        expect(task).toBeNull();
        expect(board.message).toBe("The task needs a title.");
        expect(board.tasks).toHaveLength(0);
    });
});

describe("deleteTask", () => {
    test("reloads the board after the delete", async () => {
        let tasks = [makeTask()];
        const { board, calls } = makeBoard((call) => {
            if (call.method === "DELETE") {
                tasks = [];

                return { status: 204 };
            }

            return loadReply(tasks)(call);
        });
        await board.load();

        const done = await board.deleteTask("t1");

        expect(done).toBe(true);
        expect(board.tasks).toHaveLength(0);
        expect(calls.some((call) => call.method === "DELETE")).toBe(true);
    });
});

describe("bulk edits", () => {
    test("bulkUpdateTasks sends the ids and the changes and swaps in the changed tasks", async () => {
        const changed = [
            makeTask({ id: "a", statusId: "s-done" }),
            makeTask({ id: "b", statusId: "s-done" }),
        ];
        const { board, calls } = makeBoard((call) =>
            call.path.endsWith("/tasks/bulk-update")
                ? { status: 200, body: changed }
                : loadReply([
                      makeTask({ id: "a" }),
                      makeTask({ id: "b" }),
                      makeTask({ id: "c" }),
                  ])(call),
        );
        await board.load();

        const answer = await board.bulkUpdateTasks(["a", "b"], {
            statusId: "s-done",
        });

        expect(answer).toHaveLength(2);
        expect(calls.at(-1)).toMatchObject({
            method: "POST",
            path: "/workspaces/w1/tasks/bulk-update",
            body: { ids: ["a", "b"], changes: { statusId: "s-done" } },
        });
        expect(board.cardsIn("s-done").map((task) => task.id)).toEqual([
            "a",
            "b",
        ]);
        expect(board.cardsIn("s-todo").map((task) => task.id)).toEqual(["c"]);
    });

    test("bulkUpdateTasks keeps the tasks and shows the message when the server refuses", async () => {
        const { board } = makeBoard((call) =>
            call.path.endsWith("/tasks/bulk-update")
                ? {
                      status: 400,
                      body: { message: "Task b is not in this workspace." },
                  }
                : loadReply([makeTask({ id: "a" })])(call),
        );
        await board.load();

        const answer = await board.bulkUpdateTasks(["a", "b"], {
            priority: "high",
        });

        expect(answer).toBeNull();
        expect(board.message).toBe("Task b is not in this workspace.");
        expect(board.tasks[0]?.priority).toBe("none");
    });

    test("bulkDeleteTasks reloads the board after the delete", async () => {
        let deleted = false;
        const { board, calls } = makeBoard((call) => {
            if (call.path.endsWith("/tasks/bulk-delete")) {
                deleted = true;

                return { status: 204 };
            }

            return loadReply(deleted ? [] : [makeTask({ id: "a" })])(call);
        });
        await board.load();

        const done = await board.bulkDeleteTasks(["a"]);

        expect(done).toBe(true);
        expect(
            calls.find((call) => call.path.endsWith("/bulk-delete"))?.body,
        ).toEqual({ ids: ["a"] });
        expect(board.tasks).toEqual([]);
    });
});

describe("reload", () => {
    test("refreshes the lists without leaving the ready state", async () => {
        let tasks = [makeTask()];
        const { board } = makeBoard((call) => loadReply(tasks)(call));
        await board.load();

        const states: string[] = [];
        tasks = [makeTask(), makeTask({ id: "t2" })];
        const pending = board.reload();
        states.push(board.state);
        await pending;
        states.push(board.state);

        expect(states).toEqual(["ready", "ready"]);
        expect(board.tasks).toHaveLength(2);
    });

    test("keeps the old lists and reports a failure", async () => {
        let isDown = false;
        const { board } = makeBoard((call) =>
            isDown ? { status: 500 } : loadReply([makeTask()])(call),
        );
        await board.load();

        isDown = true;
        await board.reload();

        expect(board.state).toBe("ready");
        expect(board.tasks).toHaveLength(1);
        expect(board.message).not.toBeNull();
    });
});

describe("dependencies", () => {
    test("add one and remove it", async () => {
        const dependency = {
            id: "d1",
            predecessorId: "a",
            successorId: "b",
            type: "finish_to_start",
            lagHours: 0,
        };
        const { board } = makeBoard((call) => {
            if (call.method === "POST")
                return { status: 201, body: dependency };
            if (call.method === "DELETE") return { status: 204 };

            return loadReply([])(call);
        });
        await board.load();

        await board.addDependency({ predecessorId: "a", successorId: "b" });
        expect(board.dependencies).toHaveLength(1);

        await board.removeDependency("d1");
        expect(board.dependencies).toHaveLength(0);
    });
});

/** Returns a promise and the function that settles it. */
function deferred() {
    let release!: () => void;
    const promise = new Promise<void>((resolve) => (release = resolve));

    return { promise, release };
}

describe("loads that are overtaken", () => {
    test("a load that finishes after a reset leaves the board empty", async () => {
        const hold = deferred();
        const { board } = makeBoard(
            loadReply([makeTask()]),
            () => hold.promise,
        );

        const pending = board.load();

        board.reset();
        hold.release();
        await pending;

        expect(board.state).toBe("idle");
        expect(board.tasks).toEqual([]);
        expect(board.workspace).toBeNull();
    });

    test("an older reload that finishes last does not overwrite a newer one", async () => {
        const hold = deferred();
        let reads = 0;
        let held = 0;
        const { board } = makeBoard(
            (call) => {
                if (call.path.endsWith("/tasks")) {
                    // The held older reload reaches this read after the newer one.
                    reads++;

                    return {
                        status: 200,
                        body:
                            reads === 1
                                ? [makeTask({ title: "New" })]
                                : [makeTask({ title: "Old" })],
                    };
                }

                return loadReply([])(call);
            },
            // Only the first workspaces read is held back.
            (call) =>
                call.path === "/workspaces" && held++ === 0
                    ? hold.promise
                    : undefined,
        );

        const older = board.reload();
        const newer = board.reload();

        await newer;
        hold.release();
        await older;

        expect(board.tasks.map((task) => task.title)).toEqual(["New"]);
    });
});

describe("createTask while a reload runs", () => {
    test("does not list a task twice when a reload already has it", async () => {
        const created = makeTask({ id: "new" });
        const { board } = makeBoard((call) =>
            call.method === "POST"
                ? { status: 201, body: created }
                : loadReply([created])(call),
        );
        await board.load();

        await board.createTask({ title: "Fresh", statusId: "s-todo" });

        expect(board.tasks.map((task) => task.id)).toEqual(["new"]);
    });
});

describe("expectedUpdatedAt", () => {
    test("a move sends the updatedAt the board holds, and the saved task replaces it", async () => {
        const original = makeTask({ updatedAt: "2026-12-14T08:00:00Z" });
        const saved = {
            ...original,
            statusId: "s-done",
            updatedAt: "2026-12-14T09:00:00Z",
        };
        const { board, calls } = makeBoard((call) =>
            call.method === "PUT"
                ? { status: 200, body: saved }
                : loadReply([original])(call),
        );
        await board.load();

        await board.moveTask(original, "s-done");

        expect(calls.at(-1)?.body).toMatchObject({
            expectedUpdatedAt: "2026-12-14T08:00:00Z",
        });
        expect(board.taskById("t1")?.updatedAt).toBe("2026-12-14T09:00:00Z");
    });

    test("a 409 reloads the board and shows the changed-elsewhere message", async () => {
        const stale = makeTask({ updatedAt: "2026-12-14T08:00:00Z" });
        const fresh = makeTask({
            title: "Edited by someone",
            updatedAt: "2026-12-14T09:30:00Z",
        });
        let tasks = [stale];
        const { board } = makeBoard((call) =>
            call.method === "PUT"
                ? { status: 409, body: { message: "The task changed." } }
                : loadReply(tasks)(call),
        );
        await board.load();

        tasks = [fresh];
        const saved = await board.moveTask(stale, "s-done");

        expect(saved).toBeNull();
        expect(board.message).toBe("This was changed elsewhere. Reloaded.");
        expect(board.taskById("t1")?.title).toBe("Edited by someone");
    });
});

describe("workspace currency", () => {
    test("exposes the currency of the loaded workspace and the display currency follows", async () => {
        const { board } = makeBoard(loadReply([]));

        await board.load();

        expect(board.currencyCode).toBe("INR");
        expect(displayCurrency.code).toBe("INR");
    });

    test("saves a new default currency and updates both", async () => {
        const { board, calls } = makeBoard((call) =>
            call.method === "PATCH"
                ? { status: 200, body: { ...workspace, currencyCode: "USD" } }
                : loadReply([])(call),
        );
        await board.load();

        const message = await board.setCurrency("USD");

        expect(message).toBeNull();
        expect(calls.at(-1)).toMatchObject({
            method: "PATCH",
            path: "/workspaces/w1",
            body: { currencyCode: "USD" },
        });
        expect(board.currencyCode).toBe("USD");
        expect(displayCurrency.code).toBe("USD");
    });

    test("keeps the old currency and returns the message when the save is refused", async () => {
        const { board } = makeBoard((call) =>
            call.method === "PATCH"
                ? { status: 400, body: { message: "Unknown currency." } }
                : loadReply([])(call),
        );
        await board.load();

        const message = await board.setCurrency("XXX");

        expect(message).toBe("Unknown currency.");
        expect(board.currencyCode).toBe("INR");
        expect(board.message).toBeNull();
    });
});

describe("projects on tasks", () => {
    test("toInput carries the project", () => {
        expect(toInput(makeTask({ projectId: "p1" })).projectId).toBe("p1");
        expect(toInput(makeTask()).projectId).toBeUndefined();
    });

    test("a bulk edit sends a project, or clears it", async () => {
        const { board, calls } = makeBoard((call) =>
            call.path.endsWith("/tasks/bulk-update")
                ? { status: 200, body: [makeTask({ projectId: "p2" })] }
                : loadReply([makeTask({ projectId: "p1" })])(call),
        );
        await board.load();

        await board.bulkUpdateTasks(["t1"], { projectId: "p2" });
        await board.bulkUpdateTasks(["t1"], { clearProject: true });

        const bodies = calls
            .filter((call) => call.path.endsWith("/tasks/bulk-update"))
            .map((call) => call.body);

        expect(bodies).toEqual([
            { ids: ["t1"], changes: { projectId: "p2" } },
            { ids: ["t1"], changes: { clearProject: true } },
        ]);
        expect(board.taskById("t1")?.projectId).toBe("p2");
    });
});

describe("expectedUpdatedAt precision", () => {
    test("echoes the updatedAt string unchanged, microseconds included", async () => {
        const original = makeTask({ updatedAt: "2026-12-14T08:00:00.123456Z" });
        const { board, calls } = makeBoard((call) =>
            call.method === "PUT"
                ? { status: 200, body: original }
                : loadReply([original])(call),
        );
        await board.load();

        await board.moveTask(board.tasks[0], "s-done");

        expect(calls.at(-1)?.body).toMatchObject({
            expectedUpdatedAt: "2026-12-14T08:00:00.123456Z",
        });
    });
});
