<script lang="ts">
    import { tick } from "svelte";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { board, session } from "#lib/session/current.ts";
    import { page } from "$app/state";
    import { type DragMode, dragInput } from "#lib/gantt/drag.ts";
    import { buildRows, linkDependencies, scheduledSpans } from "#lib/gantt/rows.ts";
    import {
        buildRange,
        dayWidths,
        headerCells,
        xOfTime,
    } from "#lib/gantt/scale.ts";
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { activeFilterCount, anyValue, matchingWithAncestors } from "#lib/tasks/filters.ts";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { parsePanel } from "#lib/tasks/route.ts";
    import GanttNames from "./GanttNames.svelte";
    import GanttTimeline from "./GanttTimeline.svelte";

    /** The moment the today line and the range are drawn around. */
    const now = new Date();

    /** The scrolling box that holds the timeline. */
    let scroller = $state<HTMLDivElement>();

    const panel = $derived(parsePanel(page.url.searchParams));
    const selectedTaskId = $derived(
        panel.kind === "view" || panel.kind === "edit" ? panel.taskId : null,
    );

    const dayWidth = $derived(dayWidths[ganttState.zoom]);
    const range = $derived(buildRange(scheduledSpans(board.tasks), now));
    const header = $derived(headerCells(range, ganttState.zoom));
    const todayX = $derived(xOfTime(range, now, dayWidth));

    // A filter keeps the matching tasks and their parents, so sub-tasks stay under their parent.
    const visibleIds = $derived(
        activeFilterCount({ ...ganttState.filter, priority: anyValue, search: "" }) === 0
            ? null
            : matchingWithAncestors(
                  board.tasks,
                  { ...ganttState.filter, priority: anyValue, search: "" },
                  { viewerId: session.user?.id, tags: board.tags },
              ),
    );
    const rows = $derived(buildRows(board.tasks, visibleIds, ganttState.collapsedTaskIds));
    const links = $derived(linkDependencies(rows, board.dependencies, range, dayWidth));

    /** The gap between vertical grid lines: a day when zoomed in, else a week. */
    const gridStep = $derived(ganttState.zoom === "day" ? dayWidth : dayWidth * 7);

    /** Scrolls the timeline so today is a quarter of the way in from the left. */
    export function scrollToToday(smooth = true): void {
        if (!scroller) {
            return;
        }

        const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

        scroller.scrollTo({
            left: Math.max(0, todayX - scroller.clientWidth / 4),
            behavior: smooth && !reduceMotion ? "smooth" : "auto",
        });
    }

    // Start on today, and come back to it when the zoom changes, since the pixels move.
    $effect(() => {
        void ganttState.zoom;

        if (scroller) {
            void tick().then(() => scrollToToday(false));
        }
    });

    /** Saves a drag of a bar: a new start for a move, or new hours for a resize. */
    async function commit(task: Task, mode: DragMode, deltaDays: number): Promise<void> {
        const input = dragInput(task, mode, deltaDays, range);

        if (input) {
            board.message = null;
            await board.saveTask(task.id, input);
        }
    }

    /** Opens the panel of a task. */
    function open(task: Task) {
        void openTask(task.id);
    }
</script>

{#if rows.length === 0}
    <p class="empty">No tasks to show. Clear a filter or press N to add one.</p>
{:else}
    <div class="chart">
        <GanttNames {rows} {selectedTaskId} />
        <div class="scroller" bind:this={scroller}>
            <GanttTimeline
                {rows}
                {range}
                {dayWidth}
                {header}
                {links}
                {todayX}
                {gridStep}
                onopen={open}
                oncommit={commit}
            />
        </div>
    </div>
{/if}

{#if board.message}
    <p class="form-error" role="alert">{board.message}</p>
{/if}

<style>
    .chart {
        display: flex;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        overflow: hidden;
    }

    .scroller {
        flex: 1;
        min-width: 0;
        overflow-x: auto;
    }

    .empty {
        padding: 1.5rem;
        border: 1px dashed var(--border);
        border-radius: var(--radius-large);
        color: var(--text-muted);
        text-align: center;
    }
</style>
