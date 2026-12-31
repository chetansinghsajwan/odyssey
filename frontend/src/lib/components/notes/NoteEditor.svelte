<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { fromInputValue, toInputValue } from "#lib/board/dates.ts";
    import type { NoteInput } from "#lib/notes/notes.svelte.ts";
    import { isSubmitShortcut } from "#lib/tasks/keys.ts";
    import DateTimePicker from "@odyssey/mochi/components/DateTimePicker.svelte";

    let {
        body = "",
        notedAt,
        submitLabel,
        onsave,
        oncancel,
    }: {
        /** The text to start with: empty for a new note. */
        body?: string;

        /** The time to start with, as the API sends it: now for a new note. */
        notedAt?: string;

        /** What the save button says, such as "Add note". */
        submitLabel: string;

        /** Saves the note. It returns the message to show when the save failed, or null on success. */
        onsave: (input: NoteInput) => Promise<string | null>;

        /** Closes the editor without saving. Left out for the form that adds a note. */
        oncancel?: () => void;
    } = $props();

    // The editor is made for one note, so it keeps its own copy of the starting fields.
    // svelte-ignore state_referenced_locally
    let text = $state(body);
    // svelte-ignore state_referenced_locally
    let when = $state(toInputValue(notedAt ?? new Date().toISOString()));
    let message = $state<string | null>(null);
    let saving = $state(false);

    /** Saves the note, and clears the form when it is for a new note. */
    async function save() {
        if (saving) {
            return;
        }

        saving = true;
        message = await onsave({ body: text, notedAt: fromInputValue(when) });
        saving = false;

        if (message === null && !oncancel) {
            text = "";
            when = toInputValue(new Date().toISOString());
        }
    }
</script>

<form
    class="editor"
    onsubmit={(event) => {
        event.preventDefault();
        void save();
    }}
>
    <div class="field">
        <textarea
            aria-label="Note"
            bind:value={text}
            rows="4"
            maxlength="20000"
            placeholder="Write a note"
            onkeydown={(event) => {
                if (isSubmitShortcut(event)) {
                    event.preventDefault();
                    void save();
                }
            }}
        ></textarea>
    </div>

    <div class="row">
        <DateTimePicker bind:value={when} label="Note" />
        <span class="grow"></span>
        {#if oncancel}
            <Button kind="quiet" onclick={oncancel}>Cancel</Button>
        {/if}
        <Button type="submit" disabled={saving || text.trim() === ""}>{submitLabel}</Button>
    </div>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</form>

<style>
    .editor {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .field {
        margin: 0;
    }

    textarea {
        resize: vertical;
    }

    .row {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .grow {
        flex: 1;
    }
</style>
