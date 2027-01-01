<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import CirclePlay from "@lucide/svelte/icons/circle-play";
    import CircleStop from "@lucide/svelte/icons/circle-stop";
    import ListTree from "@lucide/svelte/icons/list-tree";
    import Tag from "@lucide/svelte/icons/tag";
    import Timer from "@lucide/svelte/icons/timer";
    import User from "@lucide/svelte/icons/user";
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { TaskDraft } from "#lib/tasks/draft.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { descendantIds } from "#lib/tasks/tree.ts";
    import DateTimePicker from "@odyssey/mochi/components/DateTimePicker.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import TagPicker from "../TagPicker.svelte";
    import TaskLayout from "./TaskLayout.svelte";
    import DeleteMenu from "@odyssey/mochi/components/DeleteMenu.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";

    let {
        draft = $bindable(),
        taskId,
        endText,
        saveLabel,
        isChanged,
        isSaving,
        errorMessage,
        onsubmit,
        onclose,
        ondelete,
        shouldFocusTitle = false,
        children,
    }: {
        draft: TaskDraft;
        /** The task being edited, which cannot be its own parent. Missing when creating. */
        taskId?: string;
        /** The end to show read-only, or an empty text when it is not known until saving. */
        endText: string;
        /** What the tick button does, such as "Save task" or "Create task". */
        saveLabel: string;
        /** True when the form differs from where it started, so there is something to save or lose. */
        isChanged: boolean;
        isSaving: boolean;
        errorMessage: string | null;
        onsubmit: (event: SubmitEvent) => void;
        /** Leaves the form. The form has already asked before throwing changes away. */
        onclose: () => unknown;
        /** Offers "Delete task" in the menu. Missing when creating. */
        ondelete?: () => unknown;
        shouldFocusTitle?: boolean;
        /** More sections after the description, such as the sub-tasks. */
        children?: Snippet;
    } = $props();

    /** The form the scattered fields belong to, by its ID. */
    const formId = $props.id();

    const viewer = $derived(session.user);
    const statusOptions = $derived(
        orderedStatuses(board.statuses).map((status) => ({ value: status.id, label: status.name })),
    );
    const priorityOptions = [...priorityOrder]
        .reverse()
        .map((priority) => ({ value: priority, label: priority === "none" ? "No priority" : priorityName(priority) }));
    const projectChoices = $derived(projectOptions(projects.items, { keep: draft.projectId }));
    const assigneeOptions = $derived([
        { value: "", label: "Unassigned" },
        ...(viewer ? [{ value: viewer.id, label: "You" }] : []),
        ...(draft.assigneeId !== "" && draft.assigneeId !== viewer?.id
            ? [{ value: draft.assigneeId, label: "Someone else" }]
            : []),
    ]);
    const parentOptions = $derived.by(() => {
        const excluded = taskId ? descendantIds(taskId, board.tasks) : new Set<string>();

        return [
            { value: "", label: "None" },
            ...board.tasks
                .filter((other) => other.id !== taskId && !excluded.has(other.id))
                .map((other) => ({ value: other.id, label: other.title })),
        ];
    });

    /**
     * Puts the cursor in the title as the form appears, when asked to. The sheet is still sliding in
     * from below, so scrolling the title into view would pull the page up with it.
     */
    function focusTitle(node: HTMLTextAreaElement) {
        if (shouldFocusTitle) {
            node.focus({ preventScroll: true });
        }
    }

    /** Grows the title with its text, so its field can center it. It runs again as the title changes. */
    function fitTitle(node: HTMLTextAreaElement) {
        void draft.title;
        node.style.height = "auto";
        node.style.height = `${node.scrollHeight}px`;
    }

    /** Closes the form, asking first when that would throw changes away. */
    async function close() {
        if (isChanged && !(await ask("Discard your changes to this task?", "Discard"))) {
            return;
        }

        await onclose();
    }

    /** Escape closes like the close button, so it asks too. The page's own Escape then does nothing. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Escape" && !event.defaultPrevented) {
            event.preventDefault();
            void close();
        }
    }

    /** Submits only when there is something to save, since Ctrl+Enter skips the disabled button. */
    function submit(event: SubmitEvent) {
        if (!isChanged) {
            event.preventDefault();

            return;
        }

        onsubmit(event);
    }
</script>

<!-- The fields sit in different parts of the dialog, so they join this form by its ID. -->
<form id={formId} onsubmit={submit} novalidate></form>

<div class="keys" role="presentation" {onkeydown}>
<TaskLayout>
    {#snippet left()}
        <Button
            round
            icon={X}
            label={isChanged ? "Close without saving" : "Close"}
            kind={isChanged ? "danger" : undefined}
            onclick={close}
        />
    {/snippet}

    {#snippet right()}
        {#if ondelete}
            <DeleteMenu label="Delete task" {ondelete} />
        {/if}
        <Button round icon={Check} label={saveLabel} type="submit" form={formId} disabled={isSaving || !isChanged} />
    {/snippet}

    {#snippet title()}
        <!-- The label is the field's box, so the textarea inside can grow with its text and sit centered. -->
        <label class="title-field">
            <textarea
                form={formId}
                aria-label="Title"
                rows="1"
                required
                placeholder="What needs doing?"
                bind:value={draft.title}
                use:focusTitle
                {@attach fitTitle}
            ></textarea>
        </label>
    {/snippet}

    {#snippet facts()}
        <div class="pills">
            <Select variant="chip" label="Status" options={statusOptions} bind:value={draft.statusId} />
            <Select variant="chip" label="Priority" options={priorityOptions} bind:value={draft.priority} />
            <Select variant="chip" label="Project" options={projectChoices} bind:value={draft.projectId} />
        </div>

        <dl class="facts-box">
            <div>
                <dt><User size={16} aria-hidden="true" />Assignee</dt>
                <dd><Select variant="compact" label="Assignee" options={assigneeOptions} bind:value={draft.assigneeId} /></dd>
            </div>

            <div>
                <dt><ListTree size={16} aria-hidden="true" />Parent</dt>
                <dd><Select variant="compact" label="Parent task" options={parentOptions} bind:value={draft.parentId} /></dd>
            </div>

            <div>
                <dt><Tag size={16} aria-hidden="true" />Tags</dt>
                <dd>
                    <TagPicker
                        tags={board.tags}
                        bind:tagIds={draft.tagIds}
                        create={async (name) => {
                            const tag = await board.createTag(name);

                            return tag
                                ? { ok: true, id: tag.id }
                                : { ok: false, message: board.message ?? "The tag could not be created." };
                        }}
                    />
                </dd>
            </div>

            <div>
                <dt><CirclePlay size={16} aria-hidden="true" />Starts</dt>
                <dd><DateTimePicker label="Starts" bind:value={draft.startsAt} /></dd>
            </div>

            <div>
                <dt><Timer size={16} aria-hidden="true" />Duration</dt>
                <dd>
                    <input
                        class="cell hours"
                        form={formId}
                        type="number"
                        min="0"
                        step="0.5"
                        placeholder="0"
                        aria-label="Duration in working hours"
                        bind:value={draft.durationHours}
                    />
                    <span class="unit">working hours</span>
                </dd>
            </div>

            <div>
                <dt><CircleStop size={16} aria-hidden="true" />Ends</dt>
                <dd class="muted">{endText !== "" ? endText : "Worked out when you save"}</dd>
            </div>
        </dl>
    {/snippet}

    <section class="section">
        <h3>Description</h3>
        <textarea
            class="description"
            form={formId}
            aria-label="Description"
            rows="3"
            placeholder="Add details, links or notes"
            bind:value={draft.description}
        ></textarea>
    </section>

    {#if errorMessage}
        <p class="form-error" role="alert">{errorMessage}</p>
    {/if}

    {@render children?.()}
</TaskLayout>
</div>

<style>
    /* Only catches keys; the layout lays out as if it were not there. */
    .keys {
        display: contents;
    }

    /* The title's box holds three lines on a phone and two on a wide screen, with the text centered in it. */
    .title-field {
        display: flex;
        align-items: center;
        width: 100%;
        height: calc(3lh + 0.75rem + 2px);
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--field);
        font-size: var(--text-xl);
        font-weight: 600;
        line-height: 1.2;
        letter-spacing: -0.02em;
        cursor: text;
    }

    .title-field:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .title-field textarea {
        display: block;
        width: 100%;
        max-height: 100%;
        padding: 0;
        border: 0;
        outline: none;
        background: transparent;
        font: inherit;
        letter-spacing: inherit;
        text-align: center;
        overflow-wrap: anywhere;
        resize: none;
    }

    @media (min-width: 48rem) {
        .title-field {
            height: calc(2lh + 0.75rem + 2px);
        }

        .title-field textarea {
            text-align: start;
        }
    }

    .description {
        width: 100%;
        padding: var(--space-2) var(--space-3);
        line-height: 1.5;
        resize: vertical;
    }

    /* The facts box controls sit flush in their row: no fill, right-aligned. */
    dd :global(.select.as-compact),
    .cell {
        height: 2.25rem;
        padding: 0 var(--space-2);
        background: transparent;
        font-size: var(--text-sm);
    }

    dd :global(.select.as-compact) {
        justify-content: flex-end;
        max-width: 100%;
    }

    .hours {
        width: 4rem;
        text-align: right;
    }

    .unit,
    .muted {
        align-self: center;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    /* The pills match the view's: a full-height outline with the chosen value. */
    .pills :global(.select.as-chip) {
        height: 2.25rem;
        padding: 0 var(--space-3) 0 var(--space-3);
        color: var(--text);
        font-size: var(--text-sm);
    }

    .pills :global(.select.as-chip .current) {
        font-weight: 400;
    }
</style>
