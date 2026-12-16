import type { Priority, Tag, Task } from "../board/board.svelte";

/** The value of a filter that lets everything through. */
export const anyValue = "any";

/** What the list and the Gantt chart narrow their tasks by. */
export type TaskFilter = {
    /** When true, only tasks assigned to the signed-in user pass. */
    assigneeMe: boolean;

    /** The priority a task must have, or `any`. */
    priority: Priority | typeof anyValue;

    /** The status a task must be in, or `any`. */
    statusId: string;

    /** The tag a task must carry, or `any`. */
    tagId: string;

    /** The project a task must belong to, or `any`. */
    projectId: string;

    /** Text that must appear in the title, the description or a tag name. Empty lets all pass. */
    search: string;
};

/** What a filter needs to know besides the task itself. */
export type FilterContext = {
    /** The signed-in user's ID, or undefined before it is known. */
    viewerId: string | undefined;

    /** The workspace tags, to match a search against tag names. */
    tags: Tag[];
};

/** Returns a filter that lets every task through. */
export function emptyFilter(): TaskFilter {
    return {
        assigneeMe: false,
        priority: anyValue,
        statusId: anyValue,
        tagId: anyValue,
        projectId: anyValue,
        search: "",
    };
}

/** Counts the narrowing parts of a filter that are switched on, for a "Filter" badge. */
export function activeFilterCount(filter: TaskFilter): number {
    return [
        filter.assigneeMe,
        filter.priority !== anyValue,
        filter.statusId !== anyValue,
        filter.tagId !== anyValue,
        filter.projectId !== anyValue,
        filter.search.trim() !== "",
    ].filter(Boolean).length;
}

/** Reports whether a task passes a filter. */
export function matchesFilter(
    task: Task,
    filter: TaskFilter,
    context: FilterContext,
): boolean {
    if (filter.assigneeMe && task.assigneeId !== context.viewerId) {
        return false;
    }

    if (filter.priority !== anyValue && task.priority !== filter.priority) {
        return false;
    }

    if (filter.statusId !== anyValue && task.statusId !== filter.statusId) {
        return false;
    }

    if (filter.tagId !== anyValue && !task.tagIds.includes(filter.tagId)) {
        return false;
    }

    if (filter.projectId !== anyValue && task.projectId !== filter.projectId) {
        return false;
    }

    const needle = filter.search.trim().toLowerCase();
    if (needle === "") {
        return true;
    }

    const tagNames = task.tagIds.map(
        (tagId) => context.tags.find((tag) => tag.id === tagId)?.name ?? "",
    );

    return [task.title, task.description, ...tagNames].some((text) =>
        text.toLowerCase().includes(needle),
    );
}

/**
 * Returns the IDs of the tasks that pass a filter, plus every ancestor of those tasks, so a
 * matching sub-task is still shown under its parent in a tree.
 */
export function matchingWithAncestors(
    tasks: Task[],
    filter: TaskFilter,
    context: FilterContext,
): Set<string> {
    const byId = new Map(tasks.map((task) => [task.id, task]));
    const visible = new Set<string>();

    for (const task of tasks) {
        if (!matchesFilter(task, filter, context)) {
            continue;
        }

        let current: Task | undefined = task;

        while (current && !visible.has(current.id)) {
            visible.add(current.id);
            current = current.parentId ? byId.get(current.parentId) : undefined;
        }
    }

    return visible;
}
