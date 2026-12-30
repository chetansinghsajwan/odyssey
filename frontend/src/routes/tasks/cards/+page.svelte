<script lang="ts">
    import CardTile from "#lib/components/tasks/cards/CardTile.svelte";
    import ListToolbar from "#lib/components/tasks/list/ListToolbar.svelte";
    import { board } from "#lib/session/current.ts";
    import { formatLongDay } from "#lib/tasks/format.ts";
    import { groupTasks } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { passesFilter } from "#lib/tasks/shown.ts";

    /** The status tab picked, or "" for all. */
    let statusId = $state("");

    /** The moment overdue ends are measured against. */
    const now = new Date();

    // Sub-tasks stay inside their parent, so the cards are top-level tasks only, in the list's order.
    const shown = $derived(board.tasks.filter((task) => !task.parentId && passesFilter(task)));
    const ordered = $derived(groupTasks(shown, listState.groupBy, listState.sortBy, board.statuses).flatMap((group) => group.tasks));
    const tabs = $derived([
        { id: "", label: "All", count: ordered.length },
        ...orderedStatuses(board.statuses).map((status) => ({
            id: status.id,
            label: status.name,
            count: ordered.filter((task) => task.statusId === status.id).length,
        })),
    ]);
    const cards = $derived(statusId === "" ? ordered : ordered.filter((task) => task.statusId === statusId));
</script>

<svelte:head>
    <title>Cards - Odyssey</title>
</svelte:head>

<ListToolbar />

<div class="cards-view">
    <div class="today">{formatLongDay(now)}</div>

    <div class="tabs" role="group" aria-label="Filter by status">
        {#each tabs as tab (tab.id)}
            <button type="button" class:on={tab.id === statusId} aria-pressed={tab.id === statusId} onclick={() => (statusId = tab.id)}>
                {tab.label}
                <span class="count">{tab.count}</span>
            </button>
        {/each}
    </div>

    {#if cards.length === 0}
        <p class="empty" role="status">No tasks match. Clear a filter or press N to add one.</p>
    {:else}
        <div class="grid">
            {#each cards as task (task.id)}
                <CardTile {task} {now} />
            {/each}
        </div>
    {/if}
</div>

<p class="hint">
    {cards.length}
    {cards.length === 1 ? "task" : "tasks"} shown. Sub-tasks stay inside their parent. Press N to add a task, click a card
    title to open it.
</p>

<style>
    .cards-view {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    /* Wide screens only: on a phone the header above already shows the date. */
    .today,
    .tabs {
        display: none;
    }

    .today {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .tabs {
        flex: none;
        align-items: center;
        gap: var(--space-1);
        overflow-x: auto;
    }

    .tabs button {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-1);
        height: 2.75rem;
        padding: 0 var(--space-2);
        border: 0;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
        cursor: pointer;
    }

    .tabs button.on {
        color: var(--accent);
        font-weight: 600;
    }

    .count {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        min-width: 1.25rem;
        height: 1.125rem;
        box-sizing: border-box;
        padding: 0 var(--space-1);
        border-radius: 999px;
        background: var(--border);
        color: var(--text);
        font-size: var(--text-2xs);
        font-weight: 600;
    }

    .on .count {
        background: var(--accent);
        color: var(--accent-text);
    }

    .grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(min(100%, 18.75rem), 1fr));
        gap: var(--space-3);
    }

    @media (min-width: 48rem) {
        .today {
            display: block;
        }

        .tabs {
            display: flex;
        }

        .grid {
            gap: var(--space-4);
        }
    }

    .empty {
        margin: var(--space-6) 0;
        color: var(--text-muted);
        text-align: center;
    }

    /* The hint names keys and clicks, so it shows only with a mouse and keyboard. */
    .hint {
        display: none;
        max-width: 65ch;
        margin: var(--space-4) 0 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    @media (hover: hover) and (pointer: fine) {
        .hint {
            display: block;
        }
    }
</style>
