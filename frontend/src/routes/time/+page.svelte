<script lang="ts">
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { formatDayHeading, todayDate } from "#lib/finance/dates.ts";
    import { rightClick } from "#lib/context-menu/action.ts";
    import type { MenuItem } from "#lib/context-menu/items.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import IconButton from "#lib/components/IconButton.svelte";
    import TimeEntryForm from "#lib/components/time/TimeEntryForm.svelte";
    import TimerBar from "#lib/components/time/TimerBar.svelte";
    import { board } from "#lib/session/current.ts";
    import { groupByDay } from "#lib/time/days.ts";
    import { formatDuration } from "#lib/time/durations.ts";
    import { time } from "#lib/time/current.ts";
    import type { TimeEntry, TimeEntryInput } from "#lib/time/time.svelte.ts";

    /** The entry being edited, or null. */
    let editing = $state<string | null>(null);

    /** The message about a failed delete, or null. */
    let message = $state<string | null>(null);

    const days = $derived(groupByDay(time.items));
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
            { type: "item", label: "Delete", icon: Trash, danger: true, onselect: () => remove(entry) },
        ];
    }

    /** Asks before removing an entry, because it cannot be brought back. */
    async function remove(entry: TimeEntry) {
        if (!confirm("Delete this time entry? This cannot be undone.")) {
            return;
        }

        const answer = await time.delete(entry.id);
        message = answer.ok ? null : answer.message;
    }
</script>

<svelte:head>
    <title>Time - Odyssey</title>
</svelte:head>

<PageHeader title="Time" />

<div class="page">
    <TimerBar />

    <details class="manual">
        <summary>Add an entry by hand</summary>
        <TimeEntryForm submitLabel="Add entry" onsave={add} />
    </details>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    {#if time.state === "failed"}
        <p class="form-error" role="alert">{time.message}</p>
    {:else if time.state !== "ready"}
        <p class="muted" role="status">Loading…</p>
    {:else if time.items.length === 0}
        <p class="muted">No time tracked yet. Start the timer above, or add an entry by hand.</p>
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
                            </span>
                            <span class="length">{entry.isRunning ? "Running" : formatDuration(entry.durationSeconds ?? 0)}</span>
                            <span class="actions">
                                {#if !entry.isRunning}
                                    <IconButton icon={Pencil} label="Edit entry" onclick={() => (editing = entry.id)} />
                                {/if}
                                <IconButton icon={Trash} label="Delete entry" kind="danger" onclick={() => remove(entry)} />
                            </span>
                        {/if}
                    </li>
                {/each}
            </ul>
        </section>
    {/each}
</div>

<style>
    .page {
        max-width: 44rem;
    }

    .manual {
        margin-bottom: 1.5rem;
    }

    .manual summary {
        margin-bottom: 0.5rem;
        cursor: pointer;
        color: var(--text-muted);
    }

    .muted {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .day {
        margin-bottom: 1.5rem;
    }

    h2 {
        display: flex;
        justify-content: space-between;
        margin: 0 0 0.5rem;
        font-size: var(--text-base);
    }

    .total {
        color: var(--text-muted);
        font-weight: normal;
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
        gap: 0.75rem;
        padding: 0.75rem 1rem;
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
