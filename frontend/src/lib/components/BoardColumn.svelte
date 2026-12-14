<script lang="ts">
    import { board } from "#lib/session/current.ts";
    import TaskCard from "#lib/components/TaskCard.svelte";
    import type { Status, Task } from "#lib/board/board.svelte.ts";

    let { status, onopen }: { status: Status; onopen: (task: Task) => void } = $props();

    /** The title typed in the add form. */
    let title = $state("");

    /** True while a card is being dragged over the column. */
    let isDragTarget = $state(false);

    const cards = $derived(board.cardsIn(status.id));

    /** Adds a task with the typed title to this column. */
    async function add(event: SubmitEvent) {
        event.preventDefault();

        const trimmed = title.trim();
        if (trimmed === "") {
            return;
        }

        const task = await board.createTask({ title: trimmed, statusId: status.id });
        if (task) {
            title = "";
        }
    }

    /** Moves the dropped card to this column. */
    async function drop(event: DragEvent) {
        event.preventDefault();
        isDragTarget = false;

        const taskId = event.dataTransfer?.getData("text/plain");
        const task = taskId ? board.taskById(taskId) : undefined;

        if (task && task.statusId !== status.id) {
            await board.moveTask(task, status.id);
        }
    }
</script>

<!-- The column is a drop target for dragging cards. The task panel offers a status menu as the
     way to move a card without dragging, so this needs no keyboard handler of its own. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
    class="column"
    class:drag-target={isDragTarget}
    ondragover={(event) => {
        event.preventDefault();
        isDragTarget = true;
    }}
    ondragleave={() => (isDragTarget = false)}
    ondrop={drop}
>
    <h2 class="column-title">
        {status.name}
        <span class="column-count">{cards.length}</span>
    </h2>

    <div class="column-cards">
        {#each cards as task (task.id)}
            <TaskCard {task} {onopen} />
        {/each}
    </div>

    <form class="column-add" onsubmit={add}>
        <input
            type="text"
            placeholder="Add a task"
            aria-label="Add a task to {status.name}"
            bind:value={title}
        />
    </form>
</div>
