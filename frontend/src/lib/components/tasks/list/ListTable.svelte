<script lang="ts">
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import type { Task } from "#lib/board/board.svelte.ts";
    import type { TaskGroup } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import ListRow from "./ListRow.svelte";

    let {
        groups,
        selectedTaskId,
        isCompact,
        now,
        onopen,
    }: {
        groups: TaskGroup[];
        selectedTaskId: string | null;
        isCompact: boolean;
        now: Date;
        onopen: (task: Task) => void;
    } = $props();
</script>

<!-- The table scrolls sideways on a narrow screen instead of squeezing its columns. -->
<div class="table" class:compact={isCompact}>
    <div class="scroll">
        <div class="grid">
            <div class="head">
                <span></span>
                <span>Task</span>
                <span class="wide-only">Priority</span>
                <span>Who</span>
                <span class="wide-only">Tags</span>
                <span class="wide-only">Starts</span>
                <span class="end-aligned">Ends</span>
                <span class="wide-only end-aligned">Hours</span>
            </div>

            {#each groups as group (group.key)}
                {@const isCollapsed = listState.collapsedGroups.has(group.key)}
                <button
                    class="group"
                    type="button"
                    aria-expanded={!isCollapsed}
                    onclick={() => listState.toggleGroup(group.key)}
                >
                    {#if isCollapsed}
                        <ChevronRight size={14} aria-hidden="true" />
                    {:else}
                        <ChevronDown size={14} aria-hidden="true" />
                    {/if}
                    <span class="dot" style:background={group.color}></span>
                    {group.name}
                    <span class="count">{group.tasks.length}</span>
                </button>

                {#if !isCollapsed}
                    {#each group.tasks as task (task.id)}
                        <ListRow
                            {task}
                            {isCompact}
                            {now}
                            {onopen}
                            isSelected={task.id === selectedTaskId}
                        />
                    {/each}
                {/if}
            {/each}
        </div>
    </div>
</div>

<style>
    .table {
        --list-columns: 1.75rem minmax(0, 1fr) 6rem 4rem 7.5rem 6rem 6rem 3rem;
        --list-columns-compact: minmax(0, 1fr) 1.75rem 5.25rem;

        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        overflow: hidden;
    }

    .scroll {
        overflow-x: auto;
    }

    .grid {
        min-width: 50rem;
    }

    .table.compact .grid {
        min-width: 0;
    }

    .head {
        display: grid;
        grid-template-columns: var(--list-columns);
        align-items: center;
        gap: 0.75rem;
        height: 2.125rem;
        padding: 0 1rem;
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
        font-size: 0.75rem;
    }

    .table.compact .head {
        grid-template-columns: var(--list-columns-compact);
        gap: 0.625rem;
        padding: 0 0.875rem;
    }

    .table.compact .head span:first-child,
    .table.compact .wide-only {
        display: none;
    }

    .end-aligned {
        text-align: right;
    }

    .group {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        width: 100%;
        height: 2.125rem;
        padding: 0 1rem;
        border: 0;
        border-bottom: 1px solid var(--border);
        background: color-mix(in srgb, var(--text) 4%, transparent);
        color: var(--text);
        font-size: 0.8125rem;
        font-weight: 600;
        text-align: left;
        cursor: pointer;
    }

    .dot {
        flex: none;
        width: 8px;
        height: 8px;
        border-radius: 999px;
    }

    .count {
        color: var(--text-muted);
        font-weight: 400;
    }
</style>
