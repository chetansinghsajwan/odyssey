<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { onMount } from "svelte";
    import { backdrop, dialog } from "#lib/motion.ts";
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
    import { defaultNewTaskStatus } from "#lib/tasks/status.ts";
    import TaskFields from "./TaskFields.svelte";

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

        const created = await board.createTask(draftToInput(draft));

        isSaving = false;

        if (!created) {
            errorMessage = board.message ?? "The task could not be created. Try again.";

            return;
        }

        if (createAnother) {
            lastCreated = created.title;
            draft = { ...freshDraft(), statusId: draft.statusId, priority: draft.priority };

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

<!-- The scrim only dims the page: closing is by the button, Cancel or Esc, so a stray click
     cannot throw away what was typed. -->
<div class="scrim" in:backdrop out:backdrop>
    <div
        class="dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="create-task-title"
        tabindex="-1"
        {onkeydown}
        in:dialog
        out:dialog
    >
        <header>
            <h2 id="create-task-title">New task</h2>
            <kbd>Esc</kbd>
            <button class="close" type="button" aria-label="Close" onclick={closePanel}>
                <X size={16} aria-hidden="true" />
            </button>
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
                <label class="toggle">
                    <input type="checkbox" role="switch" bind:checked={createAnother} />
                    Create another
                </label>
                {#if lastCreated}
                    <span class="created" role="status">Created "{lastCreated}"</span>
                {/if}
                <span class="grow"></span>
                <button class="button button-quiet" type="button" onclick={closePanel}>Cancel</button>
                <button class="button" type="submit" disabled={isSaving}>
                    Create task
                    <kbd class="on-button">Ctrl+Enter</kbd>
                </button>
            </footer>
        </form>
    </div>
</div>

<style>
    .scrim {
        position: fixed;
        inset: 0;
        z-index: 30;
        display: flex;
        align-items: flex-start;
        justify-content: center;
        padding: 2.75rem 1rem 1rem;
        overflow-y: auto;
        background: color-mix(in srgb, var(--text) 50%, transparent);
    }

    .dialog {
        width: min(100%, 40rem);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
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

    .on-button {
        border-color: currentColor;
        color: inherit;
        opacity: 0.7;
    }

    .close {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 1.875rem;
        height: 1.875rem;
        padding: 0;
        border: 0;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
    }

    .close:hover {
        color: var(--text);
    }

    @media (pointer: coarse) {
        .close {
            width: 2.5rem;
            height: 2.5rem;
        }

        kbd {
            display: none;
        }
    }

    .body {
        padding: 1.25rem 1.25rem 0.25rem;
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
