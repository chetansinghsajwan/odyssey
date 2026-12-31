<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Trash from "@lucide/svelte/icons/trash";
    import { tick } from "svelte";
    import type { BulkTaskChanges } from "#lib/board/board.svelte.ts";
    import { taskSelection } from "#lib/selection/current.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import BulkBar from "@odyssey/mochi/components/BulkBar.svelte";
    import DateTimePicker from "@odyssey/mochi/components/DateTimePicker.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    const choose = { value: "", label: "Choose" };

    const statusOptions = $derived([
        choose,
        ...orderedStatuses(board.statuses).map((status) => ({ value: status.id, label: status.name })),
    ]);
    const priorityOptions = [
        choose,
        ...[...priorityOrder]
            .reverse()
            .map((priority) => ({ value: priority, label: priority === "none" ? "None" : priorityName(priority) })),
    ];
    const assigneeOptions = $derived([
        choose,
        { value: "none", label: "Unassigned" },
        ...(session.user ? [{ value: session.user.id, label: `${session.user.displayName} (me)` }] : []),
    ]);
    const projectChoices = $derived([
        choose,
        { value: "none", label: "No project" },
        ...projectOptions(projects.items).slice(1),
    ]);
    const tagOptions = $derived([choose, ...board.tags.map((tag) => ({ value: tag.id, label: tag.name }))]);

    let message = $state<string | null>(null);
    let isBusy = $state(false);
    let isConfirmingDelete = $state(false);
    let isPickingStart = $state(false);
    let start = $state("");

    const count = $derived(taskSelection.size);

    /** Applies the changes to the picked tasks and says how it went. */
    async function apply(changes: BulkTaskChanges) {
        const ids = [...taskSelection.ids];

        isBusy = true;
        message = null;

        const changed = await board.bulkUpdateTasks(ids, changes);

        message = changed
            ? `Changed ${changed.length} ${changed.length === 1 ? "task" : "tasks"}.`
            : (board.message ?? "Could not change the tasks.");
        isBusy = false;
    }

    /** Applies a choice from a dropdown, then puts the dropdown back to "Choose". */
    async function pick(value: string, change: (value: string) => BulkTaskChanges, reset: () => void) {
        if (value === "") {
            return;
        }

        const applying = apply(change(value));

        // Wait for the dropdown to show the choice first, or setting it back changes nothing on screen.
        await tick();
        reset();
        await applying;
    }

    let status = $state("");
    let priority = $state("");
    let assignee = $state("");
    let project = $state("");
    let addTag = $state("");
    let removeTag = $state("");

    /** Moves the start of every picked task. Each keeps its duration. */
    async function applyStart() {
        if (start === "") {
            return;
        }

        await apply({ startsAt: new Date(start).toISOString() });
        isPickingStart = false;
        start = "";
    }

    /** Removes the picked tasks with their subtasks. */
    async function remove() {
        isBusy = true;
        message = null;

        const done = await board.bulkDeleteTasks([...taskSelection.ids]);

        isBusy = false;
        isConfirmingDelete = false;

        if (done) {
            taskSelection.clear();
        } else {
            message = board.message ?? "Could not delete the tasks.";
        }
    }
</script>

<BulkBar {count} noun="task" {message} onclear={() => taskSelection.clear()}>
    {#if isConfirmingDelete}
        <span>Delete {count} {count === 1 ? "task" : "tasks"} and their subtasks?</span>
        <IconButton icon={Check} label="Delete {count} {count === 1 ? 'task' : 'tasks'}" kind="danger" disabled={isBusy} onclick={remove} />
        <IconButton icon={X} label="Cancel" onclick={() => (isConfirmingDelete = false)} />
    {:else}
        <Select
            variant="chip"
            caption="Status"
            options={statusOptions}
            bind:value={status}
            onchange={(value) => pick(value, (id) => ({ statusId: id }), () => (status = ""))}
        />
        <Select
            variant="chip"
            caption="Priority"
            options={priorityOptions}
            bind:value={priority}
            onchange={(value) =>
                pick(value, (name) => ({ priority: name as BulkTaskChanges["priority"] }), () => (priority = ""))}
        />
        <Select
            variant="chip"
            caption="Assignee"
            options={assigneeOptions}
            bind:value={assignee}
            onchange={(value) =>
                pick(
                    value,
                    (id) => (id === "none" ? { clearAssignee: true } : { assigneeId: id }),
                    () => (assignee = ""),
                )}
        />
        <Select
            variant="chip"
            caption="Project"
            options={projectChoices}
            bind:value={project}
            onchange={(value) =>
                pick(
                    value,
                    (id) => (id === "none" ? { clearProject: true } : { projectId: id }),
                    () => (project = ""),
                )}
        />
        <Select
            variant="chip"
            caption="Add tag"
            options={tagOptions}
            bind:value={addTag}
            onchange={(value) => pick(value, (id) => ({ addTagIds: [id] }), () => (addTag = ""))}
        />
        <Select
            variant="chip"
            caption="Remove tag"
            options={tagOptions}
            bind:value={removeTag}
            onchange={(value) => pick(value, (id) => ({ removeTagIds: [id] }), () => (removeTag = ""))}
        />
        <button class="quiet" type="button" onclick={() => (isPickingStart = !isPickingStart)}>
            Start date
        </button>
        <IconButton icon={Trash} label="Delete the selected tasks" kind="danger" onclick={() => (isConfirmingDelete = true)} />

        {#if isPickingStart}
            <div class="start">
                <DateTimePicker label="Start" bind:value={start} />
                <IconButton icon={Check} label="Move start" kind="primary" disabled={isBusy || start === ""} onclick={applyStart} />
            </div>
        {/if}
    {/if}
</BulkBar>

<style>
    .start {
        display: flex;
        flex-basis: 100%;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }
</style>
