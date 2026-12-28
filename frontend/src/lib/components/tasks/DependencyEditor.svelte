<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import X from "@lucide/svelte/icons/x";
    import Select from "#lib/components/Select.svelte";
    import { board } from "#lib/session/current.ts";
    import type { DependencyType, Task } from "#lib/board/board.svelte.ts";
    import {
        type DependencyDirection,
        dependencyInputFor,
        dependencyLinesOf,
        dependencyTypes,
        describeDependency,
    } from "#lib/tasks/dependencies.ts";
    import IconButton from "../IconButton.svelte";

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

    const directions: { value: DependencyDirection; label: string }[] = [
        { value: "waits-for", label: "Waits for" },
        { value: "blocks", label: "Blocks" },
    ];
    const taskOptions = $derived([
        { value: "", label: "Choose a task" },
        ...otherTasks.map((other) => ({ value: other.id, label: other.title })),
    ]);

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
        <Select variant="compact" label="Direction" options={directions} bind:value={direction} />
        <Select variant="compact" grow label="Task to link" options={taskOptions} bind:value={otherTaskId} />
        <Select variant="compact" label="Dependency type" options={dependencyTypes} bind:value={type} />
        <label class="lag">
            <input type="number" step="0.5" aria-label="Lag in hours" bind:value={lagHours} />
            h
        </label>
        <IconButton icon={Plus} label="Add dependency" type="submit" />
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

    .lag input {
        padding: 0.3125rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        font-size: var(--text-sm);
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
