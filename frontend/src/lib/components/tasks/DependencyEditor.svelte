<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import X from "@lucide/svelte/icons/x";
    import { board } from "#lib/session/current.ts";
    import type { DependencyType, Task } from "#lib/board/board.svelte.ts";
    import {
        type DependencyDirection,
        dependencyInputFor,
        dependencyLinesOf,
        dependencyTypes,
        describeDependency,
    } from "#lib/tasks/dependencies.ts";

    let { task }: { task: Task } = $props();

    // The new dependency being filled in.
    let direction = $state<DependencyDirection>("waits-for");
    let otherTaskId = $state("");
    let type = $state<DependencyType>("finish_to_start");
    let lagHours = $state("0");

    /** The message about the last failed dependency action, or null. */
    let message = $state<string | null>(null);

    const lines = $derived(dependencyLinesOf(task.id, board.dependencies));
    const otherTasks = $derived(board.tasks.filter((other) => other.id !== task.id));

    /** Adds the dependency that is filled in. */
    async function add(event: SubmitEvent) {
        event.preventDefault();

        if (otherTaskId === "") {
            message = "Choose the task to link.";

            return;
        }

        const lag = Number(lagHours);
        if (!Number.isFinite(lag)) {
            message = "The lag must be a number of hours.";

            return;
        }

        message = null;

        const created = await board.addDependency(
            dependencyInputFor(task.id, direction, otherTaskId, type, lag),
        );

        if (!created) {
            message = board.message;

            return;
        }

        otherTaskId = "";
        lagHours = "0";
    }

    /** Removes a dependency. */
    async function remove(dependencyId: string) {
        message = null;

        if (!(await board.removeDependency(dependencyId))) {
            message = board.message;
        }
    }
</script>

<section class="section">
    <h3>Dependencies <span class="light">saved as you change them</span></h3>

    {#each lines as line (line.dependency.id)}
        <div class="existing">
            <span class="kind">{line.direction === "waits-for" ? "Waits for" : "Blocks"}</span>
            <span class="name">{board.taskById(line.otherTaskId)?.title ?? "(deleted task)"}</span>
            <span class="kind">{describeDependency(line.dependency)}</span>
            <button class="icon" type="button" aria-label="Remove this dependency" onclick={() => remove(line.dependency.id)}>
                <X size={14} aria-hidden="true" />
            </button>
        </div>
    {/each}

    <form class="add" onsubmit={add}>
        <select aria-label="Direction" bind:value={direction}>
            <option value="waits-for">Waits for</option>
            <option value="blocks">Blocks</option>
        </select>
        <select class="task" aria-label="Task to link" bind:value={otherTaskId}>
            <option value="">Choose a task</option>
            {#each otherTasks as other (other.id)}
                <option value={other.id}>{other.title}</option>
            {/each}
        </select>
        <select aria-label="Dependency type" bind:value={type}>
            {#each dependencyTypes as entry (entry.value)}
                <option value={entry.value}>{entry.label}</option>
            {/each}
        </select>
        <label class="lag">
            <input type="number" step="0.5" aria-label="Lag in hours" bind:value={lagHours} />
            h
        </label>
        <button class="button button-quiet add-button" type="submit">
            <Plus size={14} aria-hidden="true" />
            Add dependency
        </button>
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

    .existing {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        font-size: var(--text-sm);
    }

    .name {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .kind {
        flex: none;
        padding: 0 0.375rem;
        border: 1px solid var(--border);
        border-radius: 6px;
        color: var(--text-muted);
        font-size: var(--text-2xs);
    }

    .add {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem;
        border: 1px dashed var(--border);
        border-radius: var(--radius);
    }

    select,
    .lag input {
        padding: 0.3125rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        font-size: var(--text-sm);
    }

    .task {
        flex: 1 1 8rem;
        min-width: 0;
    }

    .lag {
        display: inline-flex;
        align-items: center;
        gap: 0.25rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .lag input {
        width: 4rem;
    }

    .add-button {
        padding: 0.3125rem 0.625rem;
        font-size: var(--text-sm);
        font-weight: 500;
    }

    .icon {
        display: inline-flex;
        padding: 0.25rem;
        border: 0;
        border-radius: 6px;
        background: none;
        color: var(--text-muted);
        cursor: pointer;
    }

    .icon:hover {
        color: var(--red);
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
