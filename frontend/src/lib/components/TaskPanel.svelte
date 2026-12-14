<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { board, session } from "#lib/session/current.ts";
    import { fromInputValue, toInputValue } from "#lib/board/dates.ts";
    import type { Dependency, Task, TaskInput } from "#lib/board/board.svelte.ts";

    let {
        task,
        onopen,
        onclose,
    }: {
        task: Task;
        onopen: (task: Task) => void;
        onclose: () => void;
    } = $props();

    /** The names of the four dependency types, as shown in the form. */
    const dependencyTypes: { value: Dependency["type"]; label: string }[] = [
        { value: "finish_to_start", label: "Finish to start" },
        { value: "start_to_start", label: "Start to start" },
        { value: "finish_to_finish", label: "Finish to finish" },
        { value: "start_to_finish", label: "Start to finish" },
    ];

    // The form fields, filled from the task whenever the task changes.
    let title = $state("");
    let description = $state("");
    let priority = $state<Task["priority"]>("none");
    let statusId = $state("");
    let assignedToMe = $state(false);
    let startsAt = $state("");
    let endsAt = $state("");
    let durationHours = $state("");
    let isEndPinned = $state(false);
    let selectedTagIds = $state<string[]>([]);

    // The small forms for tags, subtasks and dependencies.
    let newTag = $state("");
    let newSubtask = $state("");
    let predecessorId = $state("");
    let dependencyType = $state<Dependency["type"]>("finish_to_start");
    let lagHours = $state("0");

    $effect(() => {
        title = task.title;
        description = task.description;
        priority = task.priority;
        statusId = task.statusId;
        assignedToMe = task.assigneeId !== undefined && task.assigneeId === session.user?.id;
        startsAt = toInputValue(task.startsAt);
        endsAt = toInputValue(task.endsAt);
        durationHours = task.durationHours === undefined ? "" : String(task.durationHours);
        isEndPinned = task.isEndPinned;
        selectedTagIds = [...task.tagIds];
    });

    const subtasks = $derived(board.subtasksOf(task.id));
    const waitsFor = $derived(board.dependencies.filter((d) => d.successorId === task.id));
    const blocks = $derived(board.dependencies.filter((d) => d.predecessorId === task.id));
    const otherTasks = $derived(board.tasks.filter((other) => other.id !== task.id));

    /** Returns the title of a task by ID, for listing dependencies. */
    function titleOf(taskId: string): string {
        return board.taskById(taskId)?.title ?? "(deleted task)";
    }

    /** Saves the form as a full replacement of the task. */
    async function save(event: SubmitEvent) {
        event.preventDefault();

        const input: TaskInput = {
            parentId: task.parentId,
            title,
            description,
            priority,
            statusId,
            assigneeId: assignedToMe ? session.user?.id : undefined,
            startsAt: fromInputValue(startsAt),
            // A pinned end is the one the user chose, and the duration follows from it. Otherwise
            // the duration is the one the user chose, and the server works out the end.
            isEndPinned: isEndPinned && endsAt !== "",
            endsAt: isEndPinned ? fromInputValue(endsAt) : undefined,
            durationHours:
                !isEndPinned && durationHours !== "" ? Number(durationHours) : undefined,
            tagIds: selectedTagIds,
        };

        await board.saveTask(task.id, input);
    }

    /** Asks before removing the task, because its subtasks go with it. */
    async function remove() {
        if (!confirm(`Delete "${task.title}" and its subtasks?`)) {
            return;
        }

        if (await board.deleteTask(task.id)) {
            onclose();
        }
    }

    /** Adds a tag with the typed name and selects it. */
    async function addTag(event: SubmitEvent) {
        event.preventDefault();

        const name = newTag.trim();
        if (name === "") {
            return;
        }

        const tag = await board.createTag(name);
        if (tag) {
            selectedTagIds = [...selectedTagIds, tag.id];
            newTag = "";
        }
    }

    /** Adds a subtask in the first to-do status. */
    async function addSubtask(event: SubmitEvent) {
        event.preventDefault();

        const name = newSubtask.trim();
        const status = board.statuses.find((s) => s.category === "to_do") ?? board.statuses[0];

        if (name === "" || !status) {
            return;
        }

        const created = await board.createTask({
            title: name,
            statusId: status.id,
            parentId: task.id,
        });
        if (created) {
            newSubtask = "";
        }
    }

    /** Makes this task wait for the chosen one. */
    async function addDependency(event: SubmitEvent) {
        event.preventDefault();

        if (predecessorId === "") {
            return;
        }

        const created = await board.addDependency({
            predecessorId,
            successorId: task.id,
            type: dependencyType,
            lagHours: Number(lagHours) || 0,
        });
        if (created) {
            predecessorId = "";
            lagHours = "0";
        }
    }
</script>

<aside class="panel" aria-label="Task details">
    <div class="panel-head">
        <h2>Task</h2>
        <button
            class="icon-button"
            type="button"
            aria-label="Close the task"
            title="Close"
            onclick={onclose}
        >
            <X size={16} aria-hidden="true" />
        </button>
    </div>

    <form onsubmit={save}>
        <label class="field">
            <span>Title</span>
            <input type="text" required bind:value={title} />
        </label>

        <label class="field">
            <span>Description</span>
            <textarea rows="3" bind:value={description}></textarea>
        </label>

        <div class="field-row">
            <label class="field">
                <span>Status</span>
                <select bind:value={statusId}>
                    {#each board.statuses as status (status.id)}
                        <option value={status.id}>{status.name}</option>
                    {/each}
                </select>
            </label>

            <label class="field">
                <span>Priority</span>
                <select bind:value={priority}>
                    <option value="none">None</option>
                    <option value="low">Low</option>
                    <option value="medium">Medium</option>
                    <option value="high">High</option>
                    <option value="urgent">Urgent</option>
                </select>
            </label>
        </div>

        <label class="check">
            <input type="checkbox" bind:checked={assignedToMe} />
            Assigned to me
        </label>

        <fieldset class="group">
            <legend>Schedule</legend>

            <label class="field">
                <span>Starts</span>
                <input type="datetime-local" bind:value={startsAt} />
            </label>

            <label class="check">
                <input type="checkbox" bind:checked={isEndPinned} />
                Fix the end (the duration follows from it)
            </label>

            {#if isEndPinned}
                <label class="field">
                    <span>Ends</span>
                    <input type="datetime-local" bind:value={endsAt} />
                </label>
                <p class="form-hint">
                    Duration: {task.durationHours === undefined
                        ? "set when you save"
                        : `${task.durationHours} working hours`}
                </p>
            {:else}
                <label class="field">
                    <span>Duration in working hours</span>
                    <input type="number" min="0" step="0.5" bind:value={durationHours} />
                </label>
                <p class="form-hint">
                    The end is worked out from the start and the working week{task.endsAt
                        ? `: ${new Date(task.endsAt).toLocaleString()}`
                        : ""}.
                </p>
            {/if}
        </fieldset>

        <fieldset class="group">
            <legend>Tags</legend>

            {#each board.tags as tag (tag.id)}
                <label class="check">
                    <input type="checkbox" value={tag.id} bind:group={selectedTagIds} />
                    {tag.name}
                </label>
            {/each}
        </fieldset>

        {#if board.message}
            <p class="form-error" role="alert">{board.message}</p>
        {/if}

        <div class="panel-actions">
            <button class="button" type="submit">Save</button>
            <button class="button button-danger" type="button" onclick={remove}>Delete</button>
        </div>
    </form>

    <form class="inline-form" onsubmit={addTag}>
        <input type="text" placeholder="New tag" aria-label="New tag" bind:value={newTag} />
        <button class="button button-quiet" type="submit">Add tag</button>
    </form>

    <section class="group">
        <h3>Subtasks</h3>

        <ul class="plain-list">
            {#each subtasks as subtask (subtask.id)}
                <li>
                    <button class="link-button" type="button" onclick={() => onopen(subtask)}>
                        {subtask.title}
                    </button>
                </li>
            {/each}
        </ul>

        <form class="inline-form" onsubmit={addSubtask}>
            <input
                type="text"
                placeholder="Add a subtask"
                aria-label="Add a subtask"
                bind:value={newSubtask}
            />
        </form>
    </section>

    <section class="group">
        <h3>Dependencies</h3>

        <ul class="plain-list">
            {#each waitsFor as dependency (dependency.id)}
                <li>
                    Waits for <strong>{titleOf(dependency.predecessorId)}</strong>
                    ({dependencyTypes.find((t) => t.value === dependency.type)?.label.toLowerCase()}{dependency.lagHours
                        ? `, lag ${dependency.lagHours} h`
                        : ""})
                    <button
                        class="link-button"
                        type="button"
                        onclick={() => board.removeDependency(dependency.id)}
                    >
                        Remove
                    </button>
                </li>
            {/each}
            {#each blocks as dependency (dependency.id)}
                <li>Blocks <strong>{titleOf(dependency.successorId)}</strong></li>
            {/each}
        </ul>

        <form onsubmit={addDependency}>
            <label class="field">
                <span>This task waits for</span>
                <select bind:value={predecessorId}>
                    <option value="">Choose a task</option>
                    {#each otherTasks as other (other.id)}
                        <option value={other.id}>{other.title}</option>
                    {/each}
                </select>
            </label>

            <div class="field-row">
                <label class="field">
                    <span>Type</span>
                    <select bind:value={dependencyType}>
                        {#each dependencyTypes as type (type.value)}
                            <option value={type.value}>{type.label}</option>
                        {/each}
                    </select>
                </label>

                <label class="field">
                    <span>Lag in hours</span>
                    <input type="number" step="0.5" bind:value={lagHours} />
                </label>
            </div>

            <button class="button button-quiet" type="submit">Add dependency</button>
        </form>
    </section>
</aside>
