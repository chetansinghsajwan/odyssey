<script lang="ts">
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { collapse } from "@odyssey/mochi/motion.ts";
    import { taskSelection } from "#lib/selection/current.ts";
    import type { TaskGroup } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import ListRow from "./ListRow.svelte";

    let {
        groups,
        selectedTaskId,
        now,
        onopen,
    }: {
        groups: TaskGroup[];
        selectedTaskId: string | null;
        now: Date;
        onopen: (task: Task) => void;
    } = $props();

    /** The ids of the rows on screen, in order, which a shift-click range runs through. */
    const order = $derived(
        groups
            .filter((group) => !listState.collapsedGroups.has(group.key))
            .flatMap((group) => group.tasks.map((task) => task.id)),
    );

    /** A click picks the row when the selection takes it, and opens the task otherwise. */
    function clickRow(event: MouseEvent, task: Task) {
        if (!taskSelection.click(event, task.id, order)) {
            onopen(task);
        }
    }
</script>

<!-- The table scrolls sideways on a narrow screen instead of squeezing its columns. -->
<div class="table">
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
                    <span class="chevron" class:collapsed={isCollapsed}>
                        <ChevronDown size={14} aria-hidden="true" />
                    </span>
                    <span class="dot" style:background={group.color}></span>
                    {group.name}
                    <span class="count">{group.tasks.length}</span>
                </button>

                {#if !isCollapsed}
                    <div transition:collapse>
                        {#each group.tasks as task (task.id)}
                            <ListRow
                                {task}
                                {now}
                                isPicked={taskSelection.has(task.id)}
                                onclickrow={clickRow}
                                isSelected={task.id === selectedTaskId}
                            />
                        {/each}
                    </div>
                {/if}
            {/each}
        </div>
    </div>
</div>

<style>
    .table {
        --list-columns: 1.75rem minmax(0, 1fr) 6rem 4rem 7.5rem 6rem 6rem 3rem;

        border: 0;
        background: transparent;
    }

    /* A phone has no columns to line up, so the head goes and the rows fill the width. */
    .head {
        display: none;
        grid-template-columns: var(--list-columns);
        align-items: center;
        gap: var(--space-3);
        height: 2.125rem;
        padding: 0 var(--space-4);
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .end-aligned {
        text-align: right;
    }

    .group {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        width: 100%;
        height: 2.5rem;
        margin: 0;
        padding: 0 var(--row-pad);
        border: 0;
        border-radius: 0;
        background: transparent;
        color: var(--accent);
        font-family: inherit;
        font-size: var(--text-sm);
        font-weight: 600;
        text-align: left;
        cursor: pointer;
    }

    /* On a phone a group is a section label, small and in the accent colour, with its fold arrow at the end. */
    .chevron {
        display: inline-flex;
        order: 3;
        margin-left: auto;
        transition: transform var(--motion);
    }

    .chevron.collapsed {
        transform: rotate(-90deg);
    }

    .dot {
        flex: none;
        width: 8px;
        height: 8px;
        border-radius: 999px;
    }

    .group .dot {
        display: none;
    }

    .count {
        color: var(--text-muted);
        font-weight: 400;
    }

    /* On a wide screen the rows are a table that scrolls sideways when it does not fit. */
    @media (min-width: 48rem) {
        .scroll {
            overflow-x: auto;
        }

        .grid {
            min-width: 50rem;
        }

        .head {
            display: grid;
        }

        .group {
            height: 3rem;
            color: var(--text);
            font-family: var(--font-display);
            font-size: var(--text-md);
        }

        .group .dot {
            display: block;
        }

        .chevron {
            order: 0;
            margin-left: 0;
        }
    }
</style>
