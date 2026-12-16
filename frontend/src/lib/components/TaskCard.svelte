<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board } from "#lib/session/current.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { formatMoment } from "#lib/board/dates.ts";
    import { priorityName } from "#lib/tasks/grouping.ts";
    import type { Task } from "#lib/board/board.svelte.ts";

    let { task, onopen }: { task: Task; onopen: (task: Task) => void } = $props();

    const isPicked = $derived(taskSelection.has(task.id));

    /** A click picks the card when the selection takes it, and opens the task otherwise. */
    function click(event: MouseEvent) {
        const order = orderedStatuses(board.statuses).flatMap((status) =>
            board.cardsIn(status.id).map((card) => card.id),
        );

        if (!taskSelection.click(event, task.id, order)) {
            onopen(task);
        }
    }

    const subtaskCount = $derived(board.subtasksOf(task.id).length);
    const tagNames = $derived(
        task.tagIds
            .map((tagId) => board.tags.find((tag) => tag.id === tagId)?.name)
            .filter((name): name is string => name !== undefined),
    );
</script>

<div class="slot">
<button
    class="task-card"
    class:picked={isPicked}
    type="button"
    draggable="true"
    ondragstart={(event) => event.dataTransfer?.setData("text/plain", task.id)}
    onclick={click}
>
    <span class="task-title">{task.title}</span>

    <span class="task-meta">
        {#if task.priority !== "none"}
            <span class="badge priority-{task.priority}">{priorityName(task.priority)}</span>
        {/if}
        {#if task.endsAt}
            <span>Ends {formatMoment(task.endsAt)}</span>
        {/if}
        {#if subtaskCount > 0}
            <span>{subtaskCount} {subtaskCount === 1 ? "subtask" : "subtasks"}</span>
        {/if}
    </span>

    {#if tagNames.length > 0}
        <span class="task-meta">
            {#each tagNames as name (name)}
                <span class="badge badge-tag">{name}</span>
            {/each}
        </span>
    {/if}
</button>
    <button
        class="pick"
        type="button"
        role="checkbox"
        aria-checked={isPicked}
        aria-label="Select {task.title}"
        onclick={() => taskSelection.toggle(task.id)}
    >
        {#if isPicked}
            <Check size={11} strokeWidth={3} aria-hidden="true" />
        {/if}
    </button>
</div>

<style>
    .slot {
        position: relative;
        display: flex;
    }

    .slot > :global(.task-card) {
        user-select: none;
    }

    /* A checkbox to pick the row for a bulk edit, for touch screens where there is no shift-click. */
    .pick {
        position: absolute;
        top: 0.625rem;
        right: 0.625rem;
        display: none;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 1.25rem;
        height: 1.25rem;
        padding: 0;
        border: 1.5px solid var(--text-muted);
        border-radius: 4px;
        background: var(--surface);
        color: var(--accent-text);
        cursor: pointer;
    }

    .pick[aria-checked="true"] {
        border-color: var(--accent);
        background: var(--accent);
    }

    @media (pointer: coarse) {
        .pick {
            display: inline-flex;
        }
    }
</style>
