<script lang="ts">
    import LoadError from "#lib/components/LoadError.svelte";
    import Skeleton from "#lib/components/Skeleton.svelte";
    import { ask } from "#lib/confirm/current.ts";
    import Copy from "@lucide/svelte/icons/copy";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { formatDayHeading, todayDate } from "#lib/finance/dates.ts";
    import { rightClick } from "#lib/context-menu/action.ts";
    import { copyText } from "#lib/context-menu/clipboard.ts";
    import type { MenuItem } from "#lib/context-menu/items.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import IconButton from "#lib/components/IconButton.svelte";
    import NoteEditor from "#lib/components/notes/NoteEditor.svelte";
    import { groupByDay } from "#lib/notes/days.ts";
    import { notes } from "#lib/notes/current.ts";
    import type { Note, NoteInput } from "#lib/notes/notes.svelte.ts";

    /** The note being edited, or null. */
    let editing = $state<string | null>(null);

    /** The message about a failed delete, or null. */
    let message = $state<string | null>(null);

    const days = $derived(groupByDay(notes.items));
    const today = $derived(todayDate());

    /** Writes the time of a note, such as `9:42 am`. */
    function timeOf(note: Note): string {
        return new Date(note.notedAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
    }

    /** Adds a note. It returns the message to show, or null on success. */
    async function add(input: NoteInput): Promise<string | null> {
        const answer = await notes.create(input);

        return answer.ok ? null : answer.message;
    }

    /** Saves a change to a note, and closes the editor when it worked. */
    async function change(note: Note, input: NoteInput): Promise<string | null> {
        const answer = await notes.update(note.id, input);

        if (answer.ok) {
            editing = null;
        }

        return answer.ok ? null : answer.message;
    }

    /** The right-click menu of a note: edit it, copy its text, or delete it. */
    function menuOf(note: Note): MenuItem[] {
        return [
            { type: "item", label: "Edit", icon: Pencil, onselect: () => void (editing = note.id) },
            { type: "item", label: "Copy text", icon: Copy, onselect: async () => void (await copyText(note.body)) },
            { type: "separator" },
            { type: "item", label: "Delete", icon: Trash, danger: true, onselect: () => remove(note) },
        ];
    }

    /** Asks before removing a note, because it cannot be brought back. */
    async function remove(note: Note) {
        if (!await ask("Delete this note? This cannot be undone.")) {
            return;
        }

        const answer = await notes.delete(note.id);
        message = answer.ok ? null : answer.message;
    }
</script>

<svelte:head>
    <title>Notes - Odyssey</title>
</svelte:head>

<PageHeader title="Notes" />

<div class="page">
    <section class="compose" aria-label="New note">
        <NoteEditor submitLabel="Add note" onsave={add} />
    </section>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    {#if notes.state === "failed"}
        <LoadError message={notes.message} retry={() => notes.retry()} />
    {:else if notes.state !== "ready"}
        <Skeleton />
    {:else if notes.items.length === 0}
        <p class="muted">No notes yet. Write one above, and give it a time to place it on your timeline.</p>
    {/if}

    {#each days as day (day.date)}
        <section class="day" aria-labelledby="day-{day.date}">
            <h2 id="day-{day.date}">{formatDayHeading(day.date, today)}</h2>

            <ul class="list">
                {#each day.notes as note (note.id)}
                    <li use:rightClick={() => menuOf(note)}>
                        {#if editing === note.id}
                            <NoteEditor
                                body={note.body}
                                notedAt={note.notedAt}
                                submitLabel="Save"
                                onsave={(input) => change(note, input)}
                                oncancel={() => (editing = null)}
                            />
                        {:else}
                            <span class="time">{timeOf(note)}</span>
                            <p class="body">{note.body}</p>
                            <span class="actions">
                                <IconButton icon={Pencil} label="Edit note" onclick={() => (editing = note.id)} />
                                <IconButton icon={Trash} label="Delete note" kind="danger" onclick={() => remove(note)} />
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

    .compose {
        margin-bottom: var(--space-6);
        padding: var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .muted {
        color: var(--text-muted);
    }

    .day {
        margin-bottom: var(--space-6);
    }

    h2 {
        margin: 0 0 var(--space-2);
        font-size: var(--text-md);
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
        grid-template-columns: 4.5rem minmax(0, 1fr) auto;
        gap: var(--space-3);
        padding: var(--space-3) var(--space-4);
    }

    li + li {
        border-top: 1px solid var(--border);
    }

    @media (max-width: 48rem) {
        li {
            padding-inline: var(--space-3);
        }
    }

    /* The editor fills the whole row. */
    li :global(.editor) {
        grid-column: 1 / -1;
    }

    .time {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .body {
        max-width: 65ch;
        margin: 0;
        overflow-wrap: anywhere;
        white-space: pre-wrap;
    }

    .actions {
        display: inline-flex;
        align-items: start;
    }
</style>
