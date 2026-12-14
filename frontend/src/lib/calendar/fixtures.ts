import type { Status, Task } from "../board/board.svelte";

/** The statuses of a test workspace. */
export const statuses: Status[] = [
    { id: "s-todo", name: "To do", category: "to_do", position: 1 },
    {
        id: "s-doing",
        name: "In progress",
        category: "in_progress",
        position: 2,
    },
    { id: "s-done", name: "Done", category: "done", position: 3 },
];

/** Builds a task for a test: an hour on Monday 14 Dec 2026 from 09:00 in the viewer's zone. */
export function makeTask(overrides: Partial<Task> = {}): Task {
    return {
        id: "t1",
        title: "Write the plan",
        description: "",
        statusId: "s-todo",
        priority: "none",
        startsAt: new Date(2026, 11, 14, 9, 0).toISOString(),
        endsAt: new Date(2026, 11, 14, 10, 0).toISOString(),
        durationHours: 1,
        isEndPinned: false,
        tagIds: [],
        createdAt: "2026-12-01T00:00:00Z",
        updatedAt: "2026-12-01T00:00:00Z",
        ...overrides,
    };
}
