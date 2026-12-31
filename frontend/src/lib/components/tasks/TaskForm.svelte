<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import CirclePlay from "@lucide/svelte/icons/circle-play";
    import CircleStop from "@lucide/svelte/icons/circle-stop";
    import ListTree from "@lucide/svelte/icons/list-tree";
    import Tag from "@lucide/svelte/icons/tag";
    import Timer from "@lucide/svelte/icons/timer";
    import User from "@lucide/svelte/icons/user";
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
    import DialogShell from "./DialogShell.svelte";

    let {
        draft = $bindable(),
        taskId,
        endText,
        saveLabel,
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
        isSaving: boolean;
        errorMessage: string | null;
        onsubmit: (event: SubmitEvent) => void;
        /** Leaves the form; whatever was typed is thrown away. */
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
</script>

<!-- The fields sit in different parts of the dialog, so they join this form by its ID. -->
<form id={formId} {onsubmit} novalidate></form>

<DialogShell closeLabel="Close without saving" isCloseDanger {onclose} {ondelete}>
    {#snippet primary()}
        <button class="round save" type="submit" form={formId} aria-label={saveLabel} disabled={isSaving}>
            <Check size={22} strokeWidth={2.4} aria-hidden="true" />
        </button>
    {/snippet}

    {#snippet title()}
        <textarea
            form={formId}
            aria-label="Title"
            rows="3"
            required
            placeholder="What needs doing?"
            bind:value={draft.title}
            use:focusTitle
        ></textarea>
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
</DialogShell>

<style>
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
