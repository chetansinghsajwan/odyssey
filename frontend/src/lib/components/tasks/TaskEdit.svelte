<script lang="ts">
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
    import PanelShell from "./PanelShell.svelte";
    import SubtaskEditor from "./SubtaskEditor.svelte";
    import TaskFields from "./TaskFields.svelte";

    let { task }: { task: Task } = $props();

    // The layout keys this component by the task, so the form starts from the task once.
    let baseline = $state(untrack(() => draftFromTask(task)));
    let draft = $state(untrack(() => draftFromTask(task)));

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

        const saved = await board.saveTask(task.id, draftToInput(draft, task));

        isSaving = false;

        if (!saved) {
            errorMessage = board.message ?? "The task could not be saved. Try again.";

            return;
        }

        isSaved = true;
        editGuard.isDirty = false;
        await openTask(task.id);
    }
</script>

<PanelShell crumb="Editing: {task.title}" isEditing>
    <form id="edit-task-form" onsubmit={save} novalidate>
        <TaskFields bind:draft taskId={task.id} {endText} />

        {#if errorMessage}
            <p class="form-error" role="alert">{errorMessage}</p>
        {/if}
    </form>

    <SubtaskEditor {task} />
    <DependencyEditor {task} />

    {#snippet footer()}
        <span class="hint">Changes to the fields show for everyone once saved.</span>
        <span class="grow"></span>
        <button class="button button-quiet small" type="button" onclick={() => openTask(task.id)}>
            Cancel
        </button>
        <button class="button small" type="submit" form="edit-task-form" disabled={isSaving}>
            <Check size={14} aria-hidden="true" />
            Save task
        </button>
    {/snippet}
</PanelShell>

<style>
    .small {
        padding: 0.3125rem 0.75rem;
        font-size: var(--text-sm);
    }

    .hint {
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .grow {
        flex: 1;
    }
</style>
