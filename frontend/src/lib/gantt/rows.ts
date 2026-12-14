import type { Dependency, Task } from "../board/board.svelte";
import { childrenIndex } from "../tasks/tree";
import type { BarBox } from "./arrows";
import { type DayRange, xOfTime } from "./scale";

/** The height of one row of the chart in pixels. */
export const rowHeight = 34;

/** The height of the two header rows in pixels. The names column and the timeline share it. */
export const headerHeight = 52;

/** The smallest width a bar is drawn with, so a short task can still be seen and grabbed. */
export const minBarWidth = 8;

/** The time a task occupies, in milliseconds since the epoch. */
export type TimeSpan = { start: number; end: number };

/** A row of the chart that shows a task. */
export type TaskRow = {
    kind: "task";

    /** The task. */
    task: Task;

    /** How deep the task is in the tree: 0 for a top-level task. */
    depth: number;

    /** True when the task has sub-tasks, which are shown or hidden by the chevron. */
    hasChildren: boolean;

    /** True when the task has sub-tasks and they are hidden. */
    isCollapsed: boolean;

    /** The span the bar covers, or null when the task is unscheduled. */
    span: TimeSpan | null;

    /** True when the span comes from the sub-tasks because the task has none of its own. */
    isSpanDerived: boolean;
};

/** The heading row above the tasks that have no schedule. */
export type UnscheduledRow = { kind: "unscheduled"; count: number };

/** One row of the chart, top to bottom. */
export type GanttRow = TaskRow | UnscheduledRow;

/** Returns the task's own span, or null when it has no start or no end. */
function ownSpan(task: Task): TimeSpan | null {
    if (!task.startsAt || !task.endsAt) {
        return null;
    }

    const start = new Date(task.startsAt).getTime();
    const end = new Date(task.endsAt).getTime();

    return { start, end: Math.max(start, end) };
}

/** Returns the earliest start and latest end of some spans, or null for none. */
function unionOf(spans: (TimeSpan | null)[]): TimeSpan | null {
    const present = spans.filter((span): span is TimeSpan => span !== null);

    if (present.length === 0) {
        return null;
    }

    return {
        start: Math.min(...present.map((span) => span.start)),
        end: Math.max(...present.map((span) => span.end)),
    };
}

/**
 * Builds the rows of the chart. Top-level tasks with a schedule come first, by start, each
 * followed by its sub-tasks unless it is collapsed. Then an "Unscheduled" heading and the
 * top-level tasks with no schedule. A task with no schedule of its own takes the span of its
 * sub-tasks. `visibleIds` limits the rows to the tasks a filter lets through; null shows all.
 */
export function buildRows(
    tasks: Task[],
    visibleIds: Set<string> | null,
    collapsedIds: Set<string>,
): GanttRow[] {
    const index = childrenIndex(tasks);
    const spans = new Map<
        string,
        { span: TimeSpan | null; derived: boolean }
    >();

    const spanOf = (
        task: Task,
    ): { span: TimeSpan | null; derived: boolean } => {
        const known = spans.get(task.id);
        if (known) {
            return known;
        }

        const own = ownSpan(task);
        const result = own
            ? { span: own, derived: false }
            : {
                  span: unionOf(
                      (index.get(task.id) ?? []).map(
                          (child) => spanOf(child).span,
                      ),
                  ),
                  derived: true,
              };

        spans.set(task.id, result);

        return result;
    };

    const isShown = (task: Task) =>
        visibleIds === null || visibleIds.has(task.id);

    const byStart = (a: Task, b: Task): number =>
        (spanOf(a).span?.start ?? Infinity) -
            (spanOf(b).span?.start ?? Infinity) || 0;

    const rows: GanttRow[] = [];

    const addTask = (task: Task, depth: number) => {
        const children = (index.get(task.id) ?? []).filter(isShown);
        const isCollapsed = children.length > 0 && collapsedIds.has(task.id);
        const { span, derived } = spanOf(task);

        rows.push({
            kind: "task",
            task,
            depth,
            hasChildren: children.length > 0,
            isCollapsed,
            span,
            isSpanDerived: span !== null && derived,
        });

        if (isCollapsed) {
            return;
        }

        for (const child of [...children].sort(byStart)) {
            addTask(child, depth + 1);
        }
    };

    const topLevel = (index.get("") ?? []).filter(isShown);
    const scheduled = topLevel.filter((task) => spanOf(task).span !== null);
    const unscheduled = topLevel.filter((task) => spanOf(task).span === null);

    for (const task of [...scheduled].sort(byStart)) {
        addTask(task, 0);
    }

    if (unscheduled.length > 0) {
        rows.push({ kind: "unscheduled", count: unscheduled.length });

        for (const task of unscheduled) {
            addTask(task, 0);
        }
    }

    return rows;
}

/** Returns the box a bar takes on the chart, or null for a row without a bar. */
export function barBoxOf(
    row: GanttRow,
    rowIndex: number,
    range: DayRange,
    dayWidth: number,
): BarBox | null {
    if (row.kind !== "task" || row.span === null) {
        return null;
    }

    const left = xOfTime(range, new Date(row.span.start), dayWidth);
    const right = xOfTime(range, new Date(row.span.end), dayWidth);

    return {
        left,
        right: Math.max(right, left + minBarWidth),
        centerY: rowIndex * rowHeight + rowHeight / 2,
    };
}

/** One arrow to draw: the dependency and the bars it joins. */
export type ArrowLink = {
    dependency: Dependency;
    from: BarBox;
    to: BarBox;
};

/** Finds the dependencies whose two tasks both have a bar in the rows, with where the bars are. */
export function linkDependencies(
    rows: GanttRow[],
    dependencies: Dependency[],
    range: DayRange,
    dayWidth: number,
): ArrowLink[] {
    const boxes = new Map<string, BarBox>();

    rows.forEach((row, rowIndex) => {
        const box = barBoxOf(row, rowIndex, range, dayWidth);

        if (row.kind === "task" && box) {
            boxes.set(row.task.id, box);
        }
    });

    const links: ArrowLink[] = [];

    for (const dependency of dependencies) {
        const from = boxes.get(dependency.predecessorId);
        const to = boxes.get(dependency.successorId);

        if (from && to) {
            links.push({ dependency, from, to });
        }
    }

    return links;
}

/**
 * Returns the span of every task that has a schedule of its own, for sizing the chart. It is
 * taken from all the tasks, not only the visible rows, so collapsing or filtering does not
 * move the bars.
 */
export function scheduledSpans(tasks: Task[]): TimeSpan[] {
    return tasks.flatMap((task) => {
        const span = ownSpan(task);

        return span ? [span] : [];
    });
}
