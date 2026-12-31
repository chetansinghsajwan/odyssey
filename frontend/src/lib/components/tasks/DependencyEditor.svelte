<script lang="ts">
    import Link from "@lucide/svelte/icons/link";
    import Plus from "@lucide/svelte/icons/plus";
    import X from "@lucide/svelte/icons/x";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import { board } from "#lib/session/current.ts";
    import type { DependencyType, Task } from "#lib/board/board.svelte.ts";
    import {
        type DependencyDirection,
        dependencyInputFor,
        dependencyLinesOf,
        dependencyTypes,
        describeDependency,
    } from "#lib/tasks/dependencies.ts";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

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
    <h3><Link size={16} aria-hidden="true" />Dependencies</h3>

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
    .existing {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-height: 2.75rem;
        font-size: var(--text-md);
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
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .add {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .lag {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .lag input {
        width: 4rem;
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
