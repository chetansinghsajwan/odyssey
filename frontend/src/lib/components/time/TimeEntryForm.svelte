<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { fromInputValue, toInputValue } from "#lib/board/dates.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { durationHint, formatDuration, parseDuration } from "#lib/time/durations.ts";
    import type { TimeEntryInput } from "#lib/time/time.svelte.ts";
    import DateTimePicker from "@odyssey/mochi/components/DateTimePicker.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";

    let {
        description = "",
        taskId = "",
        projectId = "",
        startedAt,
        durationSeconds,
        submitLabel,
        onsave,
        oncancel,
    }: {
        /** The text to start with: empty for a new entry. */
        description?: string;

        /** The task to start with, or an empty text for none. */
        taskId?: string;

        /** The project to start with, or an empty text for none. */
        projectId?: string;

        /** The start to start with, as the API sends it: now for a new entry. */
        startedAt?: string;

        /** The length to start with, in seconds: empty for a new entry. */
        durationSeconds?: number;

        /** What the save button says, such as "Add entry". */
        submitLabel: string;

        /** Saves the entry. It returns the message to show when the save failed, or null on success. */
        onsave: (input: TimeEntryInput) => Promise<string | null>;

        /** Closes the form without saving. Left out for the form that adds an entry. */
        oncancel?: () => void;
    } = $props();

    // The form is made for one entry, so it keeps its own copy of the starting fields.
    // svelte-ignore state_referenced_locally
    let text = $state(description);
    // svelte-ignore state_referenced_locally
    let task = $state(taskId);
    // svelte-ignore state_referenced_locally
    let project = $state(projectId);
    // svelte-ignore state_referenced_locally
    let when = $state(toInputValue(startedAt ?? new Date().toISOString()));
    // svelte-ignore state_referenced_locally
    let length = $state(durationSeconds === undefined ? "" : formatDuration(durationSeconds));
    let message = $state<string | null>(null);
    let saving = $state(false);

    const taskOptions = $derived([
        { value: "", label: "No task" },
        ...board.tasks.map((item) => ({ value: item.id, label: item.title })),
    ]);

    // An archived project stays choosable while the entry is in it.
    const projectChoices = $derived(projectOptions(projects.items, { keep: project }));

    /** Saves the entry, and clears the form when it is for a new entry. */
    async function save() {
        if (saving) {
            return;
        }

        const seconds = parseDuration(length);
        const start = fromInputValue(when);

        if (seconds === null || start === undefined) {
            message = `Give a start and a duration, such as ${durationHint}.`;

            return;
        }

        saving = true;
        message = await onsave({
            description: text.trim(),
            taskId: task === "" ? undefined : task,
            projectId: project === "" ? undefined : project,
            startedAt: start,
            durationSeconds: seconds,
        });
        saving = false;

        if (message === null && !oncancel) {
            text = "";
            task = "";
            project = "";
            length = "";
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
    <input aria-label="Description" bind:value={text} maxlength="500" placeholder="What did you work on?" />

    <div class="row">
        <Select bind:value={task} options={taskOptions} label="Task" variant="compact" grow />
        <Select bind:value={project} options={projectChoices} label="Project" variant="compact" grow />
        <DateTimePicker bind:value={when} label="Start" />
        <input class="length" aria-label="Duration" bind:value={length} placeholder="1h 30m" />
    </div>

    <div class="row">
        <span class="grow"></span>
        {#if oncancel}
            <Button kind="quiet" onclick={oncancel}>Cancel</Button>
        {/if}
        <Button type="submit" disabled={saving}>{submitLabel}</Button>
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

    .row {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .grow {
        flex: 1;
    }

    .length {
        width: 7rem;
    }
</style>
