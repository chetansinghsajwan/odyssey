<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { rightClick } from "#lib/context-menu/action.ts";
    import { taskMenu } from "#lib/tasks/menu.ts";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board } from "#lib/session/current.ts";
    import { shownCardsIn } from "#lib/tasks/shown.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { formatMoment } from "#lib/board/dates.ts";
    import { priorityName } from "#lib/tasks/grouping.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { tagsByIds } from "#lib/tasks/tags.ts";
    import ProjectBadge from "./projects/ProjectBadge.svelte";
    import TagChip from "./tasks/TagChip.svelte";

    let { task, onopen }: { task: Task; onopen: (task: Task) => void } = $props();

    const isPicked = $derived(taskSelection.has(task.id));
    const isPending = $derived(board.isPending(task.id));

    /** A click picks the card when the selection takes it, and opens the task otherwise. */
    function click(event: MouseEvent) {
        if (isPending) {
            return;
        }

        const order = orderedStatuses(board.statuses).flatMap((status) =>
            shownCardsIn(status.id).map((card) => card.id),
        );

        if (!taskSelection.click(event, task.id, order)) {
            onopen(task);
        }
    }

    const subtaskCount = $derived(board.subtasksOf(task.id).length);
    const taskTags = $derived(tagsByIds(board.tags, task.tagIds));
</script>

<div class="slot">
<button
    class="task-card"
    use:rightClick={() => taskMenu(task)}
    class:picked={isPicked}
    class:pending={isPending}
    type="button"
    draggable={!isPending}
    ondragstart={(event) => event.dataTransfer?.setData("text/plain", task.id)}
    onclick={click}
>
    {#if task.projectId}
        <span class="task-meta"><ProjectBadge projectId={task.projectId} /></span>
    {/if}

    <span class="task-title">{task.title}</span>

    {#if isPending}
        <span class="task-meta">Saving…</span>
    {/if}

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

    {#if taskTags.length > 0}
        <span class="task-meta">
            {#each taskTags as tag (tag.id)}
                <TagChip name={tag.name} color={tag.color} />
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
        disabled={isPending}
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
        border-radius: 50%;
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
