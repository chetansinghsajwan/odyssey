<script lang="ts">
    import { page } from "$app/state";
    import { columnWidth } from "#lib/board/current.ts";
    import { board } from "#lib/session/current.ts";
    import BoardColumn from "#lib/components/BoardColumn.svelte";
    import TaskFilters from "#lib/components/tasks/TaskFilters.svelte";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { parsePanel } from "#lib/tasks/route.ts";
    import type { Task } from "#lib/board/board.svelte.ts";

    const panel = $derived(parsePanel(page.url.searchParams));

    /** Opens the panel of a task. */
    function open(task: Task) {
        void openTask(task.id);
    }
</script>

<svelte:head>
    <title>Board - Odyssey</title>
</svelte:head>

<div class="filters">
    <TaskFilters />
</div>

<div class="board" style:--column-width="{columnWidth.rem}rem">
    {#each board.statuses as status (status.id)}
        <BoardColumn {status} onopen={open} />
    {/each}
</div>

{#if board.message && panel.kind === "none"}
    <p class="form-error" role="alert">{board.message}</p>
{/if}

<style>
    .filters {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }
</style>
