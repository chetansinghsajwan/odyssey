<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import Plus from "@lucide/svelte/icons/plus";
    import X from "@lucide/svelte/icons/x";
    import { board } from "#lib/session/current.ts";
    import { type Task, toInput } from "#lib/board/board.svelte.ts";
    import { quickAdd } from "#lib/tasks/quick-add-current.ts";
    import { firstStatusOf, isDone, statusAfterTick } from "#lib/tasks/status.ts";

    let { task }: { task: Task } = $props();

    /** The title typed for a new sub-task. */
    let newTitle = $state("");

    /** The message about the last failed sub-task action, or null. */
    let message = $state<string | null>(null);

    const subtasks = $derived(board.subtasksOf(task.id));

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
    <h3>Sub-tasks <span class="light">saved as you change them</span></h3>

    {#each subtasks as subtask (subtask.id)}
        {@const done = isDone(subtask, board.statuses)}
        <div class="line">
            <button
                class="tick-box"
                class:done
                type="button"
                role="checkbox"
                aria-checked={done}
                aria-label={done ? "Mark {subtask.title} as not done" : "Mark {subtask.title} as done"}
                onclick={() => tick(subtask)}
            >
                {#if done}
                    <Check size={11} strokeWidth={3} aria-hidden="true" />
                {/if}
            </button>
            <input
                class="small-input"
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

    <form class="line" onsubmit={add}>
        <Plus size={14} aria-hidden="true" />
        <input class="small-input" type="text" placeholder="Add a sub-task" aria-label="Add a sub-task" bind:value={newTitle} />
    </form>

    {#if message}
        <p class="error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .section {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    h3 {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-xs);
        font-weight: 600;
    }

    .light {
        font-weight: 400;
    }

    .line {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        color: var(--text-muted);
    }

    .small-input {
        flex: 1;
        min-width: 0;
        padding: 0.3125rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        font-size: var(--text-sm);
    }

    .small-input:focus-visible {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    .icon {
        display: inline-flex;
        padding: 0.25rem;
        border: 0;
        border-radius: 6px;
        background: none;
        color: var(--text-muted);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    .icon:hover {
        background: color-mix(in srgb, var(--red) 14%, transparent);
        color: var(--red);
    }

    .icon:active {
        background: color-mix(in srgb, var(--red) 26%, transparent);
        transform: scale(0.92);
    }

    @media (pointer: coarse) {
        .icon {
            padding: 0.625rem;
        }
    }

    .error {
        margin: 0;
        color: var(--red);
        font-size: var(--text-xs);
    }
</style>
