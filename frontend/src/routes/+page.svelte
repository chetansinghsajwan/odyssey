<script lang="ts">
    import { board } from "#lib/session/current.ts";
    import BoardColumn from "#lib/components/BoardColumn.svelte";
    import TaskPanel from "#lib/components/TaskPanel.svelte";
    import type { Task } from "#lib/board/board.svelte.ts";

    /** The ID of the task whose panel is open, or null. */
    let openTaskId = $state<string | null>(null);

    const openTask = $derived(openTaskId ? board.taskById(openTaskId) : undefined);

    /** Opens the panel of a task. */
    function open(task: Task) {
        openTaskId = task.id;
    }
</script>

<svelte:head>
    <title>Tasks · Odyssey</title>
</svelte:head>

<h1 class="page-title">Tasks</h1>

{#if board.state === "loading" || board.state === "idle"}
    <p>Loading the board…</p>
{:else if board.state === "failed"}
    <div class="card">
        <p class="form-error" role="alert">{board.message}</p>
        <button class="button" type="button" onclick={() => board.load()}>Try again</button>
    </div>
{:else}
    <div class="board-layout">
        <div class="board">
            {#each board.statuses as status (status.id)}
                <BoardColumn {status} onopen={open} />
            {/each}
        </div>

        {#if openTask}
            <TaskPanel task={openTask} onopen={open} onclose={() => (openTaskId = null)} />
        {/if}
    </div>

    {#if board.message && !openTask}
        <p class="form-error" role="alert">{board.message}</p>
    {/if}
{/if}
