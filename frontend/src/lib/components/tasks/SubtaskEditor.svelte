<script lang="ts">
    import { Progress } from "bits-ui";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import Check from "@lucide/svelte/icons/check";
    import Plus from "@lucide/svelte/icons/plus";
    import X from "@lucide/svelte/icons/x";
    import { board } from "#lib/session/current.ts";
    import { type Task, toInput } from "#lib/board/board.svelte.ts";
    import { quickAdd } from "#lib/tasks/quick-add-current.ts";
    import { firstStatusOf, isDone, statusAfterTick } from "#lib/tasks/status.ts";
    import { subtaskProgress } from "#lib/tasks/tree.ts";

    let { task }: { task: Task } = $props();

    /** The title typed for a new sub-task. */
    let newTitle = $state("");

    /** The message about the last failed sub-task action, or null. */
    let message = $state<string | null>(null);

    const subtasks = $derived(board.subtasksOf(task.id));
    const progress = $derived(subtaskProgress(task.id, board.tasks, board.statuses));

    /** Runs a board action and keeps its failure message for this section. */
    async function attempt(action: () => Promise<unknown>) {
        message = null;
        await action();
        message = board.message;
    }

    /** Adds a sub-task in the first to-do status. */
    async function add(event: SubmitEvent) {
        event.preventDefault();

        const title = newTitle.trim();
        const status = firstStatusOf(board.statuses, "to_do") ?? board.statuses[0];

        if (title === "" || !status) {
            return;
        }

        await attempt(async () => {
            const created = await board.createTask(
                quickAdd({
                    title,
                    statusId: status.id,
                    parentId: task.id,
                }),
            );

            if (created) {
                newTitle = "";
            }
        });
    }

    /** Ticks or unticks a sub-task by moving it to a done or to-do status. */
    function tick(subtask: Task) {
        const target = statusAfterTick(subtask, board.statuses);

        if (target) {
            void attempt(() => board.moveTask(subtask, target.id));
        }
    }

    /** Saves a new title for a sub-task when its field loses focus with a changed, non-empty value. */
    function rename(subtask: Task, event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const title = input.value.trim();

        if (title === "") {
            input.value = subtask.title;

            return;
        }

        if (title !== subtask.title) {
            void attempt(() => board.saveTask(subtask.id, { ...toInput(subtask), title }));
        }
    }

    /** Removes a sub-task. */
    function remove(subtask: Task) {
        void attempt(() => board.deleteTask(subtask.id));
    }
</script>

<section class="section">
    <h3>
        <ListChecks size={16} aria-hidden="true" />
        Sub-tasks
        {#if progress.total > 0}
            <span class="light">{progress.done} of {progress.total}</span>
        {/if}
    </h3>
    {#if progress.total > 0}
        <Progress.Root class="subtask-progress" value={progress.done} max={progress.total} aria-label="Sub-tasks done">
            <i style:transform="scaleX({progress.done / progress.total})"></i>
        </Progress.Root>
    {/if}

    {#each subtasks as subtask (subtask.id)}
        {@const done = isDone(subtask, board.statuses)}
        <div class="line">
            <button
                class="tick"
                class:done
                type="button"
                role="checkbox"
                aria-checked={done}
                aria-label={done ? `Mark as not done: ${subtask.title}` : `Mark as done: ${subtask.title}`}
                onclick={() => tick(subtask)}
            >
                <span>
                    {#if done}
                        <Check size={11} strokeWidth={3} aria-hidden="true" />
                    {/if}
                </span>
            </button>
            <input
                class="small-input"
                class:done-title={done}
                type="text"
                value={subtask.title}
                aria-label="Sub-task title"
                onchange={(event) => rename(subtask, event)}
            />
            <button class="icon" type="button" aria-label="Remove the sub-task {subtask.title}" onclick={() => remove(subtask)}>
                <X size={14} aria-hidden="true" />
            </button>
        </div>
    {/each}

    <form class="line add" onsubmit={add}>
        <Plus size={16} strokeWidth={2.4} aria-hidden="true" />
        <input class="add-input" type="text" placeholder="Add sub-task" aria-label="Add a sub-task" bind:value={newTitle} />
    </form>

    {#if message}
        <p class="error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .line {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        height: 2.75rem;
    }

    .small-input {
        flex: 1;
        min-width: 0;
        height: 2.25rem;
        padding: 0 var(--space-2);
        font-size: var(--text-md);
    }

    .done-title {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    /* The add row reads as a link: accent words, no field until it has focus. */
    .add {
        color: var(--accent);
    }

    .add-input {
        flex: 1;
        min-width: 0;
        height: 2.25rem;
        padding: 0 var(--space-1);
        background: transparent;
        font-size: var(--text-md);
        font-weight: 600;
    }

    .add-input::placeholder {
        color: var(--accent);
        opacity: 1;
    }

    .add-input:focus-visible {
        background: var(--field);
    }

    .icon {
        display: inline-flex;
        padding: var(--space-1);
        border: 0;
        border-radius: 50%;
        background: none;
        color: var(--danger);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    @media (hover: hover) {
        .icon:hover {
            background: color-mix(in srgb, var(--danger) 14%, transparent);
            color: var(--danger);
        }
    }

    .icon:active {
        background: color-mix(in srgb, var(--danger) 26%, transparent);
        transform: scale(0.92);
    }

    @media (pointer: coarse) {
        .icon {
            padding: var(--space-2);
        }
    }

    .error {
        margin: 0;
        color: var(--danger);
        font-size: var(--text-sm);
    }
</style>
