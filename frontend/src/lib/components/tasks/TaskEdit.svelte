<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import { untrack } from "svelte";
    import { board } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import {
        draftFromTask,
        draftsEqual,
        draftToInput,
        validateDraft,
    } from "#lib/tasks/draft.ts";
    import { editEndText } from "#lib/tasks/end-text.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { openTask } from "#lib/tasks/navigate.ts";
    import DependencyEditor from "./DependencyEditor.svelte";
    import DialogShell from "./DialogShell.svelte";
    import SubtaskEditor from "./SubtaskEditor.svelte";
    import TaskFields from "./TaskFields.svelte";
    import IconButton from "../IconButton.svelte";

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
</script>

<DialogShell crumb="Editing: {task.title}">
    <div class="edit">
        <form id="edit-task-form" onsubmit={save} novalidate>
            <TaskFields bind:draft taskId={task.id} {endText} isWide />

            {#if errorMessage}
                <p class="form-error" role="alert">{errorMessage}</p>
            {/if}
        </form>

        <SubtaskEditor {task} />
        <DependencyEditor {task} />
    </div>

    {#snippet footer()}
        <span class="hint">Changes to the fields show for everyone once saved.</span>
        <span class="grow"></span>
        <IconButton icon={X} label="Cancel" onclick={() => openTask(task.id)} />
        <IconButton icon={Check} label="Save task" kind="primary" type="submit" form="edit-task-form" disabled={isSaving} />
    {/snippet}
</DialogShell>

<style>
    /* Fields read badly at the width of the whole dialog, so the form keeps a width of its own. */
    .edit {
        display: flex;
        flex-direction: column;
        gap: 1.25rem;
        width: min(100%, 40rem);
    }

    .hint {
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .grow {
        flex: 1;
    }
</style>
