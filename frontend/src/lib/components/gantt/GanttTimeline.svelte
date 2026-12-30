<script lang="ts">
    import type { Task } from "#lib/board/board.svelte.ts";
    import { board } from "#lib/session/current.ts";
    import type { DragMode } from "#lib/gantt/drag.ts";
    import {
        type ArrowLink,
        type GanttRow,
        barBoxOf,
        headerHeight,
        rowHeight,
    } from "#lib/gantt/rows.ts";
    import { type DayRange, type Header, isWeekendDay } from "#lib/gantt/scale.ts";
    import { formatDayAndTime } from "#lib/tasks/format.ts";
    import { statusTone } from "#lib/tasks/status.ts";
    import { completionOf } from "#lib/tasks/tree.ts";
    import GanttArrows from "./GanttArrows.svelte";
    import GanttBar from "./GanttBar.svelte";

    let {
        rows,
        range,
        dayWidth,
        header,
        links,
        todayX,
        gridStep,
        onopen,
        oncommit,
    }: {
        rows: GanttRow[];
        range: DayRange;
        dayWidth: number;
        header: Header;
        links: ArrowLink[];
        todayX: number;
        /** The distance between the vertical grid lines in pixels. */
        gridStep: number;
        onopen: (task: Task) => void;
        oncommit: (task: Task, mode: DragMode, deltaDays: number) => Promise<void>;
    } = $props();

    const width = $derived(range.dayCount * dayWidth);
    const bodyHeight = $derived(rows.length * rowHeight);
    const weekendDays = $derived(
        Array.from({ length: range.dayCount }, (_, day) => day).filter((day) => isWeekendDay(range, day)),
    );
    const bars = $derived(
        rows.flatMap((row, index) => {
            const box = barBoxOf(row, index, range, dayWidth);

            return row.kind === "task" && box ? [{ row, index, box }] : [];
        }),
    );

    /** Describes a bar for its tooltip. */
    function labelOf(task: Task): string {
        return `${task.title}: ${formatDayAndTime(task.startsAt)} to ${formatDayAndTime(task.endsAt)}`;
    }
</script>

<div class="timeline" style:width="{width}px">
    <div class="header" style:height="{headerHeight}px">
        {#each header.major as cell (cell.left)}
            <div class="major" style:left="{cell.left}px" style:width="{cell.width}px">{cell.label}</div>
        {/each}
        {#each header.minor as cell (cell.left)}
            <div class="minor" class:weekend={cell.isWeekend} style:left="{cell.left}px" style:width="{cell.width}px">
                <b>{cell.label}</b>{cell.sublabel}
            </div>
        {/each}
    </div>

    <div
        class="body"
        style:height="{bodyHeight}px"
        style:--grid-step="{gridStep}px"
        style:--row-height="{rowHeight}px"
    >
        {#each weekendDays as day (day)}
            <div class="weekend-column" style:left="{day * dayWidth}px" style:width="{dayWidth}px"></div>
        {/each}

        {#each bars as { row, index, box } (row.kind === "task" ? row.task.id : index)}
            {#if row.kind === "task"}
                <GanttBar
                    task={row.task}
                    {box}
                    rowIndex={index}
                    tone={statusTone(board.statuses.find((status) => status.id === row.task.statusId))}
                    completion={completionOf(row.task, board.tasks, board.statuses)}
                    isParent={row.hasChildren}
                    isMovable={!row.isSpanDerived}
                    {dayWidth}
                    label={labelOf(row.task)}
                    {onopen}
                    {oncommit}
                />
            {/if}
        {/each}

        <GanttArrows {links} {width} height={bodyHeight} />
    </div>

    <div class="today-line" style:left="{todayX - 1}px"></div>
    <span class="today-tag" style:left="{todayX - 14}px">Today</span>
</div>

<style>
    .timeline {
        position: relative;
    }

    .header {
        position: relative;
        border-bottom: 1px solid var(--border);
    }

    .major {
        position: absolute;
        top: 0;
        height: 50%;
        padding: var(--space-1) var(--space-1);
        border-left: 1px solid var(--border);
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
        overflow: hidden;
    }

    .minor {
        position: absolute;
        top: 50%;
        height: 50%;
        padding-top: var(--space-1);
        border-left: 1px solid color-mix(in srgb, var(--border) 60%, transparent);
        color: var(--text-muted);
        font-size: var(--text-2xs);
        line-height: 1.1;
        text-align: center;
        white-space: nowrap;
        overflow: hidden;
    }

    .minor b {
        display: block;
        color: var(--text);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .minor.weekend b {
        color: var(--text-muted);
    }

    .body {
        position: relative;
        background-image:
            repeating-linear-gradient(
                to bottom,
                transparent 0,
                transparent calc(var(--row-height) - 1px),
                color-mix(in srgb, var(--border) 60%, transparent) calc(var(--row-height) - 1px),
                color-mix(in srgb, var(--border) 60%, transparent) var(--row-height)
            ),
            repeating-linear-gradient(
                to right,
                transparent 0,
                transparent calc(var(--grid-step) - 1px),
                color-mix(in srgb, var(--border) 60%, transparent) calc(var(--grid-step) - 1px),
                color-mix(in srgb, var(--border) 60%, transparent) var(--grid-step)
            );
    }

    .weekend-column {
        position: absolute;
        top: 0;
        bottom: 0;
        background: color-mix(in srgb, var(--text) 6%, transparent);
    }

    .today-line {
        position: absolute;
        top: 0;
        bottom: 0;
        z-index: 4;
        width: 2px;
        background: var(--now);
        pointer-events: none;
    }

    .today-tag {
        position: absolute;
        top: 30px;
        z-index: 5;
        padding: 0 var(--space-1);
        border-radius: 4px;
        background: var(--now);
        color: var(--accent-text);
        font-size: var(--text-2xs);
        font-weight: 600;
        pointer-events: none;
    }
</style>
