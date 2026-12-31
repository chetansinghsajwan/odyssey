<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { AlertDialog, Collapsible } from "bits-ui";
    import { formatDayHeading, todayDate } from "@odyssey/mochi/dates.ts";
    import { rightClick } from "@odyssey/mochi/context-menu/action.ts";
    import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import TimeEntryForm from "#lib/components/time/TimeEntryForm.svelte";
    import TimerBar from "#lib/components/time/TimerBar.svelte";
    import ProjectBadge from "#lib/components/projects/ProjectBadge.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { groupByDay } from "#lib/time/days.ts";
    import { formatDuration } from "#lib/time/durations.ts";
    import { time } from "#lib/time/current.ts";
    import type { TimeEntry, TimeEntryInput } from "#lib/time/time.svelte.ts";

    /** The entry being edited, or null. */
    let editing = $state<string | null>(null);

    /** The message about a failed delete, or null. */
    let message = $state<string | null>(null);

    /** The entry waiting for the answer to the delete question, or null. */
    let deleting = $state<TimeEntry | null>(null);

    /** The project the list is narrowed to, or an empty text for all. */
    let projectFilter = $state("");

    const projectChoices = $derived([
        { value: "", label: "All projects" },
        ...projectOptions(projects.items, { all: true }).slice(1),
    ]);
    const shown = $derived(projectFilter === "" ? time.items : time.items.filter((entry) => entry.projectId === projectFilter));
    const days = $derived(groupByDay(shown));
    const today = $derived(todayDate());

    /** Writes the start of an entry, such as `9:42 am`. */
    function timeOf(entry: TimeEntry): string {
        return new Date(entry.startedAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
    }

    /** Adds an entry. It returns the message to show, or null on success. */
    async function add(input: TimeEntryInput): Promise<string | null> {
        const answer = await time.create(input);

        return answer.ok ? null : answer.message;
    }

    /** Saves a change to an entry, and closes the form when it worked. */
    async function change(entry: TimeEntry, input: TimeEntryInput): Promise<string | null> {
        const answer = await time.update(entry.id, input);

        if (answer.ok) {
            editing = null;
        }

        return answer.ok ? null : answer.message;
    }

    /** The right-click menu of a finished entry: edit it or delete it. */
    function menuOf(entry: TimeEntry): MenuItem[] {
        return [
            { type: "item", label: "Edit", icon: Pencil, onselect: () => void (editing = entry.id) },
            { type: "separator" },
            { type: "item", label: "Delete", icon: Trash, danger: true, onselect: () => void (deleting = entry) },
        ];
    }

    /** Removes the entry the dialog asked about. */
    async function confirmRemove() {
        if (!deleting) {
            return;
        }

        const answer = await time.delete(deleting.id);
        message = answer.ok ? null : answer.message;
        deleting = null;
    }
</script>

<svelte:head>
    <title>Time - Odyssey</title>
</svelte:head>

<PageHeader title="Time" />

<div class="page">
    <TimerBar />

    <Collapsible.Root class="manual">
        <Collapsible.Trigger class="manual-toggle">
            <ChevronRight size={16} aria-hidden="true" />
            Add an entry by hand
        </Collapsible.Trigger>
        <Collapsible.Content class="manual-body">
            <TimeEntryForm submitLabel="Add entry" onsave={add} />
        </Collapsible.Content>
    </Collapsible.Root>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    {#if time.state === "failed"}
        <LoadError message={time.message} retry={() => time.retry()} />
    {:else if time.state !== "ready"}
        <Skeleton />
    {:else if time.items.length === 0}
        <p class="muted">No time tracked yet. Start the timer above, or add an entry by hand.</p>
    {/if}

    {#if time.items.length > 0}
        <div class="filter"><Select bind:value={projectFilter} options={projectChoices} label="Project" variant="compact" /></div>
    {/if}

    {#each days as day (day.date)}
        <section class="day" aria-labelledby="day-{day.date}">
            <h2 id="day-{day.date}">
                {formatDayHeading(day.date, today)}
                <span class="total">{formatDuration(day.seconds)}</span>
            </h2>

            <ul class="list">
                {#each day.entries as entry (entry.id)}
                    <li use:rightClick={() => (entry.isRunning ? [] : menuOf(entry))}>
                        {#if editing === entry.id}
                            <TimeEntryForm
                                description={entry.description}
                                taskId={entry.taskId ?? ""}
                                projectId={entry.projectId ?? ""}
                                startedAt={entry.startedAt}
                                durationSeconds={entry.durationSeconds}
                                submitLabel="Save"
                                onsave={(input) => change(entry, input)}
                                oncancel={() => (editing = null)}
                            />
                        {:else}
                            <span class="time">{timeOf(entry)}</span>
                            <span class="what">
                                <span class="body">{entry.description || "No description"}</span>
                                {#if entry.taskId}
                                    <span class="muted">{board.taskById(entry.taskId)?.title ?? ""}</span>
                                {/if}
                                <ProjectBadge projectId={entry.projectId} />
                            </span>
                            <span class="length">{entry.isRunning ? "Running" : formatDuration(entry.durationSeconds ?? 0)}</span>
                            <span class="actions">
                                {#if !entry.isRunning}
                                    <Button icon={Pencil} label="Edit entry" onclick={() => (editing = entry.id)} />
                                {/if}
                                <Button icon={Trash} label="Delete entry" kind="danger" onclick={() => (deleting = entry)} />
                            </span>
                        {/if}
                    </li>
                {/each}
            </ul>
        </section>
    {/each}
</div>

<AlertDialog.Root open={deleting !== null} onOpenChange={(open) => !open && (deleting = null)}>
    <AlertDialog.Portal>
        <AlertDialog.Overlay class="confirm-scrim" />
        <AlertDialog.Content class="confirm">
            <AlertDialog.Title class="confirm-title">Delete this time entry?</AlertDialog.Title>
            <AlertDialog.Description class="confirm-text">This cannot be undone.</AlertDialog.Description>
            <div class="confirm-actions">
                <AlertDialog.Cancel>
                    {#snippet child({ props })}<Button {...props} kind="quiet">Cancel</Button>{/snippet}
                </AlertDialog.Cancel>
                <AlertDialog.Action onclick={confirmRemove}>
                    {#snippet child({ props })}<Button {...props} kind="danger">Delete</Button>{/snippet}
                </AlertDialog.Action>
            </div>
        </AlertDialog.Content>
    </AlertDialog.Portal>
</AlertDialog.Root>

<style>
    .page {
        max-width: 44rem;
    }

    .filter {
        margin-bottom: var(--space-4);
    }

    :global(.manual) {
        margin-bottom: var(--space-6);
    }

    :global(.manual-toggle) {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        margin-bottom: var(--space-2);
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--text-muted);
        font: inherit;
        cursor: pointer;
    }

    :global(.manual-toggle svg) {
        transition: rotate var(--motion);
    }

    :global(.manual-toggle[data-state="open"] svg) {
        rotate: 90deg;
    }

    :global(.confirm-scrim) {
        position: fixed;
        inset: 0;
        z-index: 80;
        background: color-mix(in srgb, var(--bg) 70%, transparent);
    }

    :global(.confirm) {
        position: fixed;
        top: 50%;
        left: 50%;
        z-index: 81;
        width: min(22rem, calc(100vw - 2rem));
        padding: var(--space-4);
        translate: -50% -50%;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
    }

    :global(.confirm-title) {
        margin: 0 0 var(--space-2);
        font-family: var(--font-display);
        font-size: var(--text-md);
    }

    :global(.confirm-text) {
        margin: 0 0 var(--space-4);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.confirm-actions) {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-2);
    }

    .muted {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .day {
        margin-bottom: var(--space-6);
    }

    h2 {
        display: flex;
        justify-content: space-between;
        margin: 0 0 var(--space-2);
        font-size: var(--text-md);
    }

    .total {
        color: var(--text-muted);
        font-weight: 400;
    }

    .list {
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        list-style: none;
    }

    li {
        display: grid;
        grid-template-columns: 4.5rem minmax(0, 1fr) auto auto;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-3) var(--row-pad);
    }

    li + li {
        border-top: 1px solid var(--border);
    }

    /* The form fills the whole row. */
    li :global(.editor) {
        grid-column: 1 / -1;
    }

    .time {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .what {
        display: flex;
        flex-direction: column;
        min-width: 0;
    }

    .body {
        overflow-wrap: anywhere;
    }

    .length {
        font-variant-numeric: tabular-nums;
    }

    .actions {
        display: inline-flex;
    }
</style>
