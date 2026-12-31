<script lang="ts" module>
    import { expoInOut } from "svelte/easing";
    import { crossfade, fade } from "svelte/transition";
    import { arrive, ms, quick } from "@odyssey/mochi/motion.ts";

    /**
     * A card that moves to another column leaves one column and arrives in the other, so people
     * see where it went. A card with no match, such as a new or deleted one, fades in or out.
     */
    const [send, receive] = crossfade({
        duration: () => ms(quick),
        easing: expoInOut,
        fallback: (node, _params, isIntro) =>
            isIntro ? arrive(node) : fade(node, { duration: ms(quick), easing: expoInOut }),
    });
</script>

<script lang="ts">
    import { flip } from "svelte/animate";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board } from "#lib/session/current.ts";
    import { quickAdd } from "#lib/tasks/quick-add-current.ts";
    import { shownCardsIn } from "#lib/tasks/shown.ts";
    import TaskCard from "#lib/components/TaskCard.svelte";
    import type { Status, Task } from "#lib/board/board.svelte.ts";

    let { status, onopen }: { status: Status; onopen: (task: Task) => void } = $props();

    /** The title typed in the add form. */
    let title = $state("");

    /** True while a card is being dragged over the column. */
    let isDragTarget = $state(false);

    const cards = $derived(shownCardsIn(status.id));

    /** Adds a task with the typed title to this column. */
    async function add(event: SubmitEvent) {
        event.preventDefault();

        const trimmed = title.trim();
        if (trimmed === "") {
            return;
        }

        // The field empties at once, so a second Enter adds nothing, and the card shows as pending.
        title = "";

        const task = await board.createTask(quickAdd({ title: trimmed, statusId: status.id }));
        if (!task && title === "") {
            title = trimmed;
        }
    }

    /** Moves the dropped card to this column. */
    async function drop(event: DragEvent) {
        event.preventDefault();
        isDragTarget = false;

        const taskId = event.dataTransfer?.getData("text/plain");
        const task = taskId ? board.taskById(taskId) : undefined;

        if (!task || board.isPending(task.id)) {
            return;
        }

        // Dropping one of the picked cards moves all of them.
        if (taskSelection.has(task.id) && taskSelection.size > 1) {
            const moving = taskSelection.ids.filter((id) => board.taskById(id)?.statusId !== status.id);

            if (moving.length > 0) {
                await board.bulkUpdateTasks(moving, { statusId: status.id });
            }

            return;
        }

        if (task.statusId !== status.id) {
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

    {#if cards.length === 0}
        <p class="column-empty">No tasks here. Drag one in or add one below.</p>
    {/if}

    <div class="column-cards">
        {#each cards as task (task.id)}
            <div
                class="card-slot"
                animate:flip={{ duration: ms(quick) }}
                in:receive={{ key: task.id }}
                out:send={{ key: task.id }}
            >
                <TaskCard {task} {onopen} />
            </div>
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
