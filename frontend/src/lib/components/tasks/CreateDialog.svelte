<script lang="ts">
    import { onMount } from "svelte";
    import { board, session } from "#lib/session/current.ts";
    import {
        type TaskDraft,
        draftsEqual,
        draftToInput,
        newDraft,
        suggestedStart,
        suggestedStartOn,
        validateDraft,
    } from "#lib/tasks/draft.ts";
    import { isSubmitShortcut } from "#lib/tasks/keys.ts";
    import { closePanel, openTask } from "#lib/tasks/navigate.ts";
    import { quickAdd } from "#lib/tasks/quick-add-current.ts";
    import { defaultNewTaskStatus } from "#lib/tasks/status.ts";
    import TaskForm from "./TaskForm.svelte";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";

    /** The day to start the new task on, such as one picked on the calendar. Without it, today. */
    let { startDate }: { startDate?: string } = $props();

    /** Builds the form values a new task starts with. */
    function freshDraft(): TaskDraft {
        return newDraft({
            statusId: defaultNewTaskStatus(board.statuses)?.id ?? "",
            assigneeId: session.user?.id ?? "",
            startsAt: startDate ? suggestedStartOn(startDate) : suggestedStart(new Date()),
        });
    }

    // The form starts from the fresh draft, and has something to create once it differs from it.
    const baseline = freshDraft();
    let draft = $state<TaskDraft>(structuredClone(baseline));
    const isChanged = $derived(!draftsEqual(draft, baseline));

    /** The message about the last failed create, or null. */
    let errorMessage = $state<string | null>(null);

    /** True while the create request is out. */
    let isSaving = $state(false);

    // A new task starts with no failure from an earlier action showing.
    onMount(() => {
        board.message = null;
    });

    /** Creates the task and opens it. */
    async function create(event: SubmitEvent) {
        event.preventDefault();

        errorMessage = validateDraft(draft);
        if (errorMessage !== null) {
            return;
        }

        isSaving = true;
        board.message = null;

        const created = await board.createTask(quickAdd(draftToInput(draft)));

        isSaving = false;

        if (!created) {
            errorMessage = board.message ?? "The task could not be created. Try again.";

            return;
        }

        await openTask(created.id);
    }

    /** Submits on Ctrl+Enter from anywhere in the dialog. */
    function onkeydown(event: KeyboardEvent) {
        if (isSubmitShortcut(event)) {
            event.preventDefault();
            (event.currentTarget as HTMLElement).querySelector("form")?.requestSubmit();
        }
    }
</script>

<!-- The same layout as the edit form. Closing is by the cross or Esc, so a stray click cannot throw away
     what was typed. -->
<Dialog
    onclose={closePanel}
    label="New task"
    width="min(100% - 3rem, 62.5rem)"
    height="min(100% - 3rem, 48.75rem)"
    sheet
    handlesEscape={false}
>
    <div class="frame" role="presentation" {onkeydown}>
        <TaskForm
            bind:draft
            endText=""
            saveLabel="Create task"
            {isChanged}
            {isSaving}
            {errorMessage}
            onsubmit={create}
            onclose={closePanel}
            shouldFocusTitle
        >
            <p class="more">Add sub-tasks and dependencies after you create it.</p>
        </TaskForm>
    </div>
</Dialog>

<style>
    .frame {
        height: 100%;
    }

    .more {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
