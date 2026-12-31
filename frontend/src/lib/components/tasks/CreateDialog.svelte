<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { Checkbox, Label } from "bits-ui";
    import { onMount } from "svelte";
    import { board, session } from "#lib/session/current.ts";
    import {
        type TaskDraft,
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
    import Modal from "@odyssey/mochi/components/Modal.svelte";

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

    let draft = $state<TaskDraft>(freshDraft());

    /** True to keep the dialog open after creating, for adding several tasks in a row. */
    let createAnother = $state(false);

    /** The message about the last failed create, or null. */
    let errorMessage = $state<string | null>(null);

    /** The title of the task created last, shown while "Create another" is on. */
    let lastCreated = $state<string | null>(null);

    /** True while the create request is out. */
    let isSaving = $state(false);

    // A new task starts with no failure from an earlier action showing.
    onMount(() => {
        board.message = null;
    });

    /** Creates the task. It opens the new task, or clears the form for the next one. */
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

        if (createAnother) {
            lastCreated = created.title;
            draft = {
                ...freshDraft(),
                statusId: draft.statusId,
                priority: draft.priority,
                projectId: draft.projectId,
            };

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
<Modal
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
            {isSaving}
            {errorMessage}
            onsubmit={create}
            onclose={closePanel}
            shouldFocusTitle
        >
            <div class="toggle">
                <Checkbox.Root id="create-another" class="ring" bind:checked={createAnother}>
                    {#snippet children({ checked })}
                        {#if checked}
                            <Check size={12} strokeWidth={3} aria-hidden="true" />
                        {/if}
                    {/snippet}
                </Checkbox.Root>
                <Label.Root for="create-another">Create another</Label.Root>
                {#if lastCreated}
                    <span class="created" role="status">Created "{lastCreated}"</span>
                {/if}
            </div>

            <p class="more">Add sub-tasks and dependencies after you create it.</p>
        </TaskForm>
    </div>
</Modal>

<style>
    .frame {
        height: 100%;
    }

    .toggle {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .created {
        color: var(--success);
    }

    .more {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
