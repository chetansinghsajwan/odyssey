<script lang="ts">
    import { board } from "#lib/session/current.ts";
    import { formatMoment } from "#lib/board/dates.ts";
    import { priorityName } from "#lib/tasks/grouping.ts";
    import type { Task } from "#lib/board/board.svelte.ts";

    let { task, onopen }: { task: Task; onopen: (task: Task) => void } = $props();

    const subtaskCount = $derived(board.subtasksOf(task.id).length);
    const tagNames = $derived(
        task.tagIds
            .map((tagId) => board.tags.find((tag) => tag.id === tagId)?.name)
            .filter((name): name is string => name !== undefined),
    );
</script>

<button
    class="task-card"
    type="button"
    draggable="true"
    ondragstart={(event) => event.dataTransfer?.setData("text/plain", task.id)}
    onclick={() => onopen(task)}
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
