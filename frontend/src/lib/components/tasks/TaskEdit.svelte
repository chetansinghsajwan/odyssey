<script lang="ts">
    import { untrack } from "svelte";
    import { board } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { confirmDeleteTask } from "#lib/tasks/delete.ts";
    import { draftFromTask, draftsEqual, draftToInput, validateDraft } from "#lib/tasks/draft.ts";
    import { editEndText } from "#lib/tasks/end-text.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { closePanel, openTask } from "#lib/tasks/navigate.ts";
    import DependencyEditor from "./DependencyEditor.svelte";
    import SubtaskEditor from "./SubtaskEditor.svelte";
    import TaskForm from "./TaskForm.svelte";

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

    /** Returns to the task's view. The form has asked already, so the layout's guard does not ask again. */
    function leave() {
        editGuard.isDirty = false;

        return openTask(task.id);
    }

    /** Asks before removing the task; once it is gone, the unsaved form has nothing left to keep. */
    async function remove() {
        if (await confirmDeleteTask(task)) {
            editGuard.isDirty = false;
            await closePanel();
        }
    }
</script>

<TaskForm
    bind:draft
    taskId={task.id}
    {endText}
    saveLabel="Save task"
    {isChanged}
    {isSaving}
    {errorMessage}
    onsubmit={save}
    onclose={leave}
    ondelete={remove}
>
    <SubtaskEditor {task} />
    <DependencyEditor {task} />
</TaskForm>
