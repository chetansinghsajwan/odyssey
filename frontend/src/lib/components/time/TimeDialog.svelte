<script lang="ts" module>
    /** What the time dialog shows: a new entry, or an entry to view or edit. */
    export type TimeDialogState = { mode: "new" } | { mode: "view" | "edit"; id: string };
</script>

<script lang="ts">
    import Pencil from "@lucide/svelte/icons/pencil";
    import X from "@lucide/svelte/icons/x";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import { formatMoment } from "@odyssey/mochi/dates.ts";
    import { board } from "#lib/session/current.ts";
    import { time } from "#lib/time/current.ts";
    import { formatDuration } from "#lib/time/durations.ts";
    import type { TimeEntryInput } from "#lib/time/time.svelte.ts";
    import DeleteMenu from "@odyssey/mochi/components/DeleteMenu.svelte";
    import ProjectBadge from "../projects/ProjectBadge.svelte";
    import TimeEntryForm from "./TimeEntryForm.svelte";

    let {
        open,
        onedit,
        onview,
        onclose,
        ondelete,
    }: {
        open: TimeDialogState;
        /** Moves from the view to the edit form. */
        onedit: () => void;
        /** Moves from the edit form back to the view. */
        onview: () => void;
        /** Closes the dialog. */
        onclose: () => void;
        /** Asks before deleting the entry, and deletes it. */
        ondelete: () => unknown;
    } = $props();

    const entry = $derived(open.mode === "new" ? undefined : time.items.find((item) => item.id === open.id));
    const label = $derived(open.mode === "view" ? "Time entry" : open.mode === "edit" ? "Edit time entry" : "Add time entry");
    const task = $derived(entry?.taskId ? board.taskById(entry.taskId) : undefined);

    /** Adds the entry, and closes the dialog when it worked. It returns the message to show, or null. */
    async function add(input: TimeEntryInput): Promise<string | null> {
        const answer = await time.create(input);

        if (answer.ok) {
            onclose();
        }

        return answer.ok ? null : answer.message;
    }

    /** Saves the change, and goes back to the view when it worked. */
    async function save(input: TimeEntryInput): Promise<string | null> {
        if (!entry) {
            return "This entry is gone.";
        }

        const answer = await time.update(entry.id, input);

        if (answer.ok) {
            onview();
        }

        return answer.ok ? null : answer.message;
    }
</script>

<!-- One dialog for adding, viewing and editing, so moving between them swaps the content in place.
     Only the view closes on a press outside, so a stray press cannot throw away what was typed. -->
<Dialog
    onclose={open.mode === "edit" ? onview : onclose}
    {label}
    width="min(100% - 3rem, 35rem)"
    sheet
    dismissOnOutside={open.mode === "view"}
>
    <DialogHeader>
        {#snippet left()}
            <Button round icon={X} label="Close" hint="Esc" onclick={onclose} />
        {/snippet}

        {#snippet right()}
            {#if open.mode === "view" && entry}
                <DeleteMenu label="Delete entry" {ondelete} />
                <Button round icon={Pencil} label="Edit entry" kind="primary" onclick={onedit} />
            {/if}
        {/snippet}
    </DialogHeader>

    <div class="body">
        {#if open.mode === "new"}
            <h2>Add time entry</h2>
            <TimeEntryForm submitLabel="Add entry" onsave={add} />
        {:else if !entry}
            <p class="muted">This entry is gone.</p>
        {:else if open.mode === "edit"}
            <h2>Edit time entry</h2>
            {#key entry.id}
                <TimeEntryForm
                    description={entry.description}
                    taskId={entry.taskId ?? ""}
                    projectId={entry.projectId ?? ""}
                    startedAt={entry.startedAt}
                    durationSeconds={entry.durationSeconds}
                    submitLabel="Save"
                    onsave={save}
                    oncancel={onview}
                />
            {/key}
        {:else}
            <h2 class="selectable">{entry.description || "No description"}</h2>
            <p class="big">{formatDuration(entry.durationSeconds ?? 0)}</p>

            <dl class="meta">
                <dt>Started</dt>
                <dd>{formatMoment(entry.startedAt)}</dd>

                {#if entry.projectId}
                    <dt>Project</dt>
                    <dd><ProjectBadge projectId={entry.projectId} /></dd>
                {/if}

                {#if task}
                    <dt>Task</dt>
                    <dd>{task.title}</dd>
                {/if}
            </dl>
        {/if}
    </div>
</Dialog>

<style>
    .body {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        padding: var(--space-4) var(--space-4) max(var(--space-6), env(safe-area-inset-bottom));
    }

    h2 {
        margin: 0;
        font-size: var(--text-xl);
        font-weight: 600;
        line-height: 1.2;
        overflow-wrap: anywhere;
    }

    .big {
        margin: 0;
        font-size: var(--text-2xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .muted {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .meta {
        display: grid;
        grid-template-columns: 5.5rem 1fr;
        gap: var(--space-2) var(--space-3);
        align-items: center;
        margin: 0;
        font-size: var(--text-sm);
    }

    dt {
        color: var(--text-muted);
    }

    dd {
        margin: 0;
        overflow-wrap: anywhere;
    }
</style>
