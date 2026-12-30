<script lang="ts">
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { board } from "#lib/session/current.ts";
    import { type GanttRow, headerHeight, rowHeight } from "#lib/gantt/rows.ts";
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { isDone, statusTone, toneColor } from "#lib/tasks/status.ts";

    let { rows, selectedTaskId }: { rows: GanttRow[]; selectedTaskId: string | null } = $props();

    /** How far each level of the tree is indented, in pixels. */
    const indentSize = 20;
</script>

<div class="names">
    <div class="head" style:height="{headerHeight}px">Task</div>

    {#each rows as row (row.kind === "task" ? row.task.id : "unscheduled")}
        {#if row.kind === "unscheduled"}
            <div class="row heading" style:height="{rowHeight}px">
                Unscheduled <span class="count">{row.count}</span>
            </div>
        {:else}
            {@const status = board.statuses.find((entry) => entry.id === row.task.statusId)}
            <div
                class="row"
                class:selected={row.task.id === selectedTaskId}
                style:height="{rowHeight}px"
                style:padding-left="{14 + row.depth * indentSize}px"
            >
                {#if row.hasChildren}
                    <button
                        class="chevron"
                        type="button"
                        aria-expanded={!row.isCollapsed}
                        aria-label={row.isCollapsed ? "Show the sub-tasks of {row.task.title}" : "Hide the sub-tasks of {row.task.title}"}
                        onclick={() => ganttState.toggleTask(row.task.id)}
                    >
                        {#if row.isCollapsed}
                            <ChevronRight size={13} aria-hidden="true" />
                        {:else}
                            <ChevronDown size={13} aria-hidden="true" />
                        {/if}
                    </button>
                {/if}
                <span class="dot" style:background={toneColor(statusTone(status))}></span>
                <button class="title" class:done={isDone(row.task, board.statuses)} type="button" onclick={() => openTask(row.task.id)}>
                    {row.task.title}
                </button>
            </div>
        {/if}
    {/each}
</div>

<style>
    .names {
        flex: none;
        width: 18.5rem;
        border-right: 1px solid var(--border);
    }

    .head {
        display: flex;
        align-items: flex-end;
        padding: 0 var(--space-3) var(--space-2);
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .row {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        padding-right: var(--space-3);
        border-bottom: 1px solid color-mix(in srgb, var(--border) 60%, transparent);
        font-size: var(--text-sm);
    }

    .row.selected {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
    }

    .heading {
        padding-left: var(--space-3);
        background: color-mix(in srgb, var(--text) 4%, transparent);
        font-weight: 600;
    }

    .count {
        color: var(--text-muted);
        font-weight: 400;
    }

    .chevron {
        display: inline-flex;
        flex: none;
        margin-left: calc(-1 * var(--space-2));
        padding: var(--space-1);
        border: 0;
        border-radius: 6px;
        background: none;
        color: var(--text-muted);
        cursor: pointer;
    }

    .dot {
        flex: none;
        width: 8px;
        height: 8px;
        border-radius: 999px;
    }

    .title {
        min-width: 0;
        padding: 0;
        overflow: hidden;
        border: 0;
        background: none;
        color: var(--text);
        text-align: left;
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
    }

    .title.done {
        color: var(--text-muted);
    }

    @media (max-width: 48rem) {
        .names {
            width: 10rem;
        }
    }
</style>
