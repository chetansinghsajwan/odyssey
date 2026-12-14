import { describe, expect, test } from "vitest";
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

            const saved = {
                ...tasks.find((task) => task.id === id)!,
                ...input,
            };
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
