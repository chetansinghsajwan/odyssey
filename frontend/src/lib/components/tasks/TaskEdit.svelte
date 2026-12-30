<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import CirclePlay from "@lucide/svelte/icons/circle-play";
    import CircleStop from "@lucide/svelte/icons/circle-stop";
    import ListTree from "@lucide/svelte/icons/list-tree";
    import Tag from "@lucide/svelte/icons/tag";
    import Timer from "@lucide/svelte/icons/timer";
    import User from "@lucide/svelte/icons/user";
    import { untrack } from "svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { confirmDeleteTask } from "#lib/tasks/delete.ts";
    import { draftFromTask, draftsEqual, draftToInput, validateDraft } from "#lib/tasks/draft.ts";
    import { editEndText } from "#lib/tasks/end-text.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { closePanel, openTask } from "#lib/tasks/navigate.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { descendantIds } from "#lib/tasks/tree.ts";
    import DateTimePicker from "../DateTimePicker.svelte";
    import Select from "../Select.svelte";
    import TagPicker from "../TagPicker.svelte";
    import DependencyEditor from "./DependencyEditor.svelte";
    import DialogShell from "./DialogShell.svelte";
    import SubtaskEditor from "./SubtaskEditor.svelte";

    let { task }: { task: Task } = $props();

    // The layout keys this component by the task, so the form starts from the task once.
    let baseline = $state(untrack(() => draftFromTask(task)));
    let draft = $state(untrack(() => draftFromTask(task)));

    /** The `updatedAt` the save expects: the opened task's, until a refused save reloads the task. */
    let expectedUpdatedAt = $state(untrack(() => task.updatedAt));

    /** The message about the last failed save, or null. */
    let errorMessage = $state<string | null>(null);

    /** True while the save request is out. */
    let isSaving = $state(false);

    /** True once a save worked, so leaving the form no longer counts as losing changes. */
    let isSaved = $state(false);

    const isChanged = $derived(!draftsEqual(draft, baseline));
    const endText = $derived(editEndText(task, draft, baseline));

    const viewer = $derived(session.user);
    const statusOptions = $derived(
        orderedStatuses(board.statuses).map((status) => ({ value: status.id, label: status.name })),
    );
    const priorityOptions = [...priorityOrder]
        .reverse()
        .map((priority) => ({ value: priority, label: priority === "none" ? "No priority" : priorityName(priority) }));
    const projectChoices = $derived(projectOptions(projects.items, { keep: draft.projectId }));
    const assigneeOptions = $derived([
        { value: "", label: "Unassigned" },
        ...(viewer ? [{ value: viewer.id, label: "You" }] : []),
        ...(draft.assigneeId !== "" && draft.assigneeId !== viewer?.id
            ? [{ value: draft.assigneeId, label: "Someone else" }]
            : []),
    ]);
    const parentOptions = $derived.by(() => {
        const excluded = descendantIds(task.id, board.tasks);

        return [
            { value: "", label: "None" },
            ...board.tasks
                .filter((other) => other.id !== task.id && !excluded.has(other.id))
                .map((other) => ({ value: other.id, label: other.title })),
        ];
    });

    // Tell the layout when there is something to lose, and clear it when the form goes away.
    $effect(() => {
        editGuard.isDirty = isChanged && !isSaved;

        return () => {
            editGuard.isDirty = false;
        };
    });

    /** Saves the form as a full replacement of the task and returns to its view. */
    async function save(event: SubmitEvent) {
        event.preventDefault();

        errorMessage = validateDraft(draft);
        if (errorMessage !== null) {
            return;
        }

        isSaving = true;
        board.message = null;

        const saved = await board.saveTask(task.id, { ...draftToInput(draft, task), expectedUpdatedAt });

        isSaving = false;

        if (!saved) {
            // A refusal reloads the task, so a second try replaces the newer copy on purpose.
            expectedUpdatedAt = board.taskById(task.id)?.updatedAt ?? expectedUpdatedAt;
            errorMessage = board.message ?? "The task could not be saved. Try again.";

            return;
        }

        isSaved = true;
        editGuard.isDirty = false;
        await openTask(task.id);
    }

    /** Asks before removing the task; once it is gone, the unsaved form has nothing left to keep. */
    async function remove() {
        if (await confirmDeleteTask(task)) {
            editGuard.isDirty = false;
            await closePanel();
        }
    }
</script>

<form id="edit-task-form" onsubmit={save} novalidate></form>

<DialogShell closeLabel="Close without saving" isCloseDanger onclose={() => openTask(task.id)} ondelete={remove}>
    {#snippet primary()}
        <button class="round save" type="submit" form="edit-task-form" aria-label="Save task" disabled={isSaving}>
            <Check size={22} strokeWidth={2.4} aria-hidden="true" />
        </button>
    {/snippet}

    {#snippet title()}
        <textarea
            form="edit-task-form"
            aria-label="Title"
            rows="3"
            required
            placeholder="What needs doing?"
            bind:value={draft.title}
        ></textarea>
    {/snippet}

    {#snippet facts()}
        <div class="pills">
            <Select variant="chip" label="Status" options={statusOptions} bind:value={draft.statusId} />
            <Select variant="chip" label="Priority" options={priorityOptions} bind:value={draft.priority} />
            <Select variant="chip" label="Project" options={projectChoices} bind:value={draft.projectId} />
        </div>

        <dl class="facts-box">
            <div>
                <dt><User size={16} aria-hidden="true" />Assignee</dt>
                <dd><Select variant="compact" label="Assignee" options={assigneeOptions} bind:value={draft.assigneeId} /></dd>
            </div>

            <div>
                <dt><ListTree size={16} aria-hidden="true" />Parent</dt>
                <dd><Select variant="compact" label="Parent task" options={parentOptions} bind:value={draft.parentId} /></dd>
            </div>

            <div>
                <dt><Tag size={16} aria-hidden="true" />Tags</dt>
                <dd>
                    <TagPicker
                        tags={board.tags}
                        bind:tagIds={draft.tagIds}
                        create={async (name) => {
                            const tag = await board.createTag(name);

                            return tag
                                ? { ok: true, id: tag.id }
                                : { ok: false, message: board.message ?? "The tag could not be created." };
                        }}
                    />
                </dd>
            </div>

            <div>
                <dt><CirclePlay size={16} aria-hidden="true" />Starts</dt>
                <dd><DateTimePicker label="Starts" bind:value={draft.startsAt} /></dd>
            </div>

            <div>
                <dt><Timer size={16} aria-hidden="true" />Duration</dt>
                <dd>
                    <input
                        class="cell hours"
                        form="edit-task-form"
                        type="number"
                        min="0"
                        step="0.5"
                        placeholder="0"
                        aria-label="Duration in working hours"
                        bind:value={draft.durationHours}
                    />
                    <span class="unit">working hours</span>
                </dd>
            </div>

            <div>
                <dt><CircleStop size={16} aria-hidden="true" />Ends</dt>
                <dd class="muted">{endText !== "" ? endText : "Worked out when you save"}</dd>
            </div>
        </dl>
    {/snippet}

    <section class="section">
        <h3>Description</h3>
        <textarea
            class="description"
            form="edit-task-form"
            aria-label="Description"
            rows="3"
            placeholder="Add details, links or notes"
            bind:value={draft.description}
        ></textarea>
    </section>

    {#if errorMessage}
        <p class="form-error" role="alert">{errorMessage}</p>
    {/if}

    <SubtaskEditor {task} />
    <DependencyEditor {task} />
</DialogShell>

<style>
    .description {
        width: 100%;
        padding: 0.625rem 0.75rem;
        line-height: 1.5;
        resize: vertical;
    }

    /* The facts box controls sit flush in their row: no fill, right-aligned. */
    dd :global(.select.as-compact),
    .cell {
        height: 2.25rem;
        padding: 0 0.5rem;
        background: transparent;
        font-size: var(--text-sm);
    }

    dd :global(.select.as-compact) {
        justify-content: flex-end;
        max-width: 100%;
    }

    .hours {
        width: 4rem;
        text-align: right;
    }

    .unit,
    .muted {
        align-self: center;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    /* The pills match the view's: a full-height outline with the chosen value. */
    .pills :global(.select.as-chip) {
        height: 2.25rem;
        padding: 0 0.75rem 0 0.875rem;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .pills :global(.select.as-chip .current) {
        font-weight: 400;
    }
</style>
