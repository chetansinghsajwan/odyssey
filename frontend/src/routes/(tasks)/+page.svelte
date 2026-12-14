<script lang="ts">
    import { page } from "$app/state";
    import { board } from "#lib/session/current.ts";
    import BoardColumn from "#lib/components/BoardColumn.svelte";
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

<div class="board">
    {#each board.statuses as status (status.id)}
        <BoardColumn {status} onopen={open} />
    {/each}
</div>

{#if board.message && panel.kind === "none"}
    <p class="form-error" role="alert">{board.message}</p>
{/if}
