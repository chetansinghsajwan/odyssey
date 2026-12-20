import { assert, describe, expect, test } from "vitest";
import type { Task, TaskInput } from "../board/board.svelte";
import { makeTask } from "./fixtures";
import { type MoveBoard, moveTask } from "./move";

/** A board that answers every save with a task, or with nothing to fail. */
function makeBoard(tasks: Task[], fails = false) {
    const saves: { id: string; input: TaskInput }[] = [];
    const board: MoveBoard = {
        tasks,
        message: null,
        async saveTask(id, input) {
            saves.push({ id, input });

            // The task is on screen already while the save is out.
            expect(board.tasks.find((task) => task.id === id)?.startsAt).toBe(
                input.startsAt,
            );

            if (fails) {
                board.message = "The task is locked.";

                return null;
            }

            const current = tasks.find((task) => task.id === id);

            assert(current, `the board has no task ${id}`);

            const saved = { ...current, ...input };
            board.tasks = board.tasks.map((task) =>
                task.id === id ? (saved as Task) : task,
            );

            return saved as Task;
        },
    };

    return { board, saves };
}

describe("moveTask", () => {
    test("moves the task at once and saves it", async () => {
        const task = makeTask();
        const { board, saves } = makeBoard([task, makeTask({ id: "t2" })]);

        const message = await moveTask(board, task, {
            dayDelta: 1,
            minuteDelta: 0,
        });

        expect(message).toBeNull();
        expect(saves).toHaveLength(1);
        expect(board.tasks[0].startsAt).toBe(
            new Date(2026, 11, 15, 9).toISOString(),
        );
    });

    test("puts the task back and returns the message when the save fails", async () => {
        const task = makeTask();
        const other = makeTask({ id: "t2" });
        const { board } = makeBoard([task, other], true);

        const message = await moveTask(board, task, {
            dayDelta: 1,
            minuteDelta: 0,
        });

        expect(message).toBe("The task is locked.");
        expect(board.tasks[0]).toBe(task);
        expect(board.tasks[1]).toBe(other);
    });

    test("does nothing for a task with no start", async () => {
        const task = makeTask({ startsAt: undefined });
        const { board, saves } = makeBoard([task]);

        expect(
            await moveTask(board, task, { dayDelta: 1, minuteDelta: 0 }),
        ).toBeNull();
        expect(saves).toHaveLength(0);
    });
});

/** A board whose saves wait until the test answers them, so moves can overlap. */
function makeSlowBoard(tasks: Task[]) {
    const saves: {
        input: TaskInput;
        answer: (task: Task | null) => void;
    }[] = [];
    const board: MoveBoard = {
        tasks,
        message: null,
        saveTask(id, input) {
            return new Promise((resolve) => {
                saves.push({
                    input,
                    answer: (task) => {
                        if (task) {
                            board.tasks = board.tasks.map((other) =>
                                other.id === id ? task : other,
                            );
                        } else {
                            board.message = "The task is locked.";
                        }

                        resolve(task);
                    },
                });
            });
        },
    };

    return { board, saves };
}

/** Lets the queued promise callbacks run. */
const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

const nextDay = { dayDelta: 1, minuteDelta: 0 };

describe("moveTask with moves that overlap", () => {
    test("saves one move at a time and joins the moves made meanwhile", async () => {
        const task = makeTask({ updatedAt: "v1" });
        const { board, saves } = makeSlowBoard([task]);

        const first = moveTask(board, task, nextDay);
        const second = moveTask(board, board.tasks[0], nextDay);
        const third = moveTask(board, board.tasks[0], nextDay);

        // Two days are shown at once, and only the first save is out.
        expect(board.tasks[0].startsAt).toBe(
            new Date(2026, 11, 17, 9).toISOString(),
        );
        expect(saves).toHaveLength(1);
        expect(saves[0].input.expectedUpdatedAt).toBe("v1");

        saves[0].answer({
            ...task,
            startsAt: new Date(2026, 11, 15, 9).toISOString(),
            updatedAt: "v2",
        });
        await flush();

        // The next save starts from the task the server confirmed, with its newer updatedAt.
        expect(saves).toHaveLength(2);
        expect(saves[1].input.expectedUpdatedAt).toBe("v2");
        expect(saves[1].input.startsAt).toBe(
            new Date(2026, 11, 17, 9).toISOString(),
        );

        saves[1].answer({
            ...task,
            startsAt: new Date(2026, 11, 17, 9).toISOString(),
            updatedAt: "v3",
        });

        expect(await Promise.all([first, second, third])).toEqual([
            null,
            null,
            null,
        ]);
        expect(board.tasks[0].updatedAt).toBe("v3");
    });

    test("a failed first save puts the task back and drops the moves behind it", async () => {
        const task = makeTask();
        const { board, saves } = makeSlowBoard([task]);

        const first = moveTask(board, task, nextDay);
        const second = moveTask(board, board.tasks[0], nextDay);

        saves[0].answer(null);

        expect(await first).toBe("The task is locked.");
        expect(await second).toBe("The task is locked.");
        expect(saves).toHaveLength(1);
        expect(board.tasks[0]).toBe(task);
    });

    test("a failed later save goes back to the last confirmed task, not the first", async () => {
        const task = makeTask({ updatedAt: "v1" });
        const { board, saves } = makeSlowBoard([task]);
        const confirmed = {
            ...task,
            startsAt: new Date(2026, 11, 15, 9).toISOString(),
            updatedAt: "v2",
        };

        const first = moveTask(board, task, nextDay);
        void moveTask(board, board.tasks[0], nextDay);

        saves[0].answer(confirmed);
        await flush();
        saves[1].answer(null);

        expect(await first).toBe("The task is locked.");
        expect(board.tasks[0]).toBe(confirmed);
    });

    test("leaves the board alone when a reload already replaced the task", async () => {
        const task = makeTask();
        const { board, saves } = makeSlowBoard([task]);
        const fresh = makeTask({ title: "Changed elsewhere" });

        const pending = moveTask(board, task, nextDay);

        // What the board does after the server answers 409: it reloads, then the save fails.
        board.tasks = [fresh];
        saves[0].answer(null);
        await pending;

        expect(board.tasks[0]).toBe(fresh);
    });

    test("moves of different tasks do not wait for each other", async () => {
        const one = makeTask();
        const two = makeTask({ id: "t2" });
        const { board, saves } = makeSlowBoard([one, two]);

        void moveTask(board, one, nextDay);
        void moveTask(board, two, nextDay);

        expect(saves).toHaveLength(2);
    });
});
