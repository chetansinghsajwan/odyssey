<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { Checkbox, Label } from "bits-ui";
    import X from "@lucide/svelte/icons/x";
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
    import TaskFields from "./TaskFields.svelte";
    import IconButton from "../IconButton.svelte";
    import Modal from "../Modal.svelte";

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

    /** The dialog's own form, which Ctrl+Enter submits. */
    let form = $state<HTMLFormElement>();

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
            form?.requestSubmit();
        }
    }
</script>

<!-- Closing is by the button, Cancel or Esc, so a stray click cannot throw away what was typed. -->
<Modal onclose={closePanel} labelledby="create-task-title" width="min(100% - 2rem, 40rem)" top handlesEscape={false}>
    <div class="frame" role="presentation" {onkeydown}>
        <header>
            <h2 id="create-task-title">New task</h2>
            <kbd>Esc</kbd>
            <IconButton icon={X} label="Close" hint="Esc" onclick={closePanel} />
        </header>

        <form bind:this={form} onsubmit={create} novalidate>
            <div class="body">
                <TaskFields bind:draft endText="" isWide shouldFocusTitle />

                {#if errorMessage}
                    <p class="form-error" role="alert">{errorMessage}</p>
                {/if}

                <p class="more">Add sub-tasks and dependencies after you create it.</p>
            </div>

            <footer>
                <div class="toggle">
                    <Checkbox.Root id="create-another" class="ring" bind:checked={createAnother}>
                        {#snippet children({ checked })}
                            {#if checked}
                                <Check size={12} strokeWidth={3} aria-hidden="true" />
                            {/if}
                        {/snippet}
                    </Checkbox.Root>
                    <Label.Root for="create-another">Create another</Label.Root>
                </div>
                {#if lastCreated}
                    <span class="created" role="status">Created "{lastCreated}"</span>
                {/if}
                <span class="grow"></span>
                <IconButton icon={Check} label="Create task" hint="Ctrl+Enter" kind="primary" type="submit" disabled={isSaving} />
            </footer>
        </form>
    </div>
</Modal>

<style>
    /* Only the fields scroll, so the title, the close button and the create button stay in view. */
    .frame,
    form {
        display: flex;
        flex-direction: column;
        min-height: 0;
    }

    header,
    footer {
        flex: none;
    }

    header {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.875rem 1.25rem;
        border-bottom: 1px solid var(--border);
    }

    h2 {
        flex: 1;
        margin: 0;
        font-size: var(--text-base);
    }

    kbd {
        padding: 0 0.3125rem;
        border: 1px solid var(--border);
        border-radius: 5px;
        color: var(--text-muted);
        font: inherit;
        font-size: var(--text-2xs);
    }

    @media (pointer: coarse) {
        kbd {
            display: none;
        }
    }

    .body {
        min-height: 0;
        padding: 1.25rem 1.25rem 0.25rem;
        overflow-y: auto;
    }

    .more {
        margin: 0 0 1rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    footer {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.625rem;
        padding: 0.875rem 1.25rem;
        border-top: 1px solid var(--border);
    }

    .toggle {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .created {
        color: var(--green);
        font-size: var(--text-sm);
    }

    .grow {
        flex: 1;
    }
</style>
