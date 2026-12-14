<script lang="ts">
    import Clock from "@lucide/svelte/icons/clock";
    import { board, session } from "#lib/session/current.ts";
    import type { TaskDraft } from "#lib/tasks/draft.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import { descendantIds } from "#lib/tasks/tree.ts";
    import TagsField from "./TagsField.svelte";

    let {
        draft = $bindable(),
        taskId,
        endText,
        isWide = false,
        shouldFocusTitle = false,
    }: {
        draft: TaskDraft;

        /** The ID of the task being edited, which cannot be its own parent. Missing when creating. */
        taskId?: string;

        /** The end to show read-only, or an empty string when it is not known until saving. */
        endText: string;

        /** True in the create dialog, which lays the fields in three columns. */
        isWide?: boolean;

        /** True to put the cursor in the title when the form appears. */
        shouldFocusTitle?: boolean;
    } = $props();

    let titleInput = $state<HTMLInputElement>();

    const statuses = $derived(orderedStatuses(board.statuses));
    const viewer = $derived(session.user);
    const parentChoices = $derived.by(() => {
        const excluded = taskId ? descendantIds(taskId, board.tasks) : new Set<string>();

        return board.tasks.filter((task) => task.id !== taskId && !excluded.has(task.id));
    });
    const hasOtherAssignee = $derived(
        draft.assigneeId !== "" && draft.assigneeId !== viewer?.id,
    );

    $effect(() => {
        if (shouldFocusTitle) {
            titleInput?.focus();
        }
    });
</script>

<div class="fields" class:wide={isWide}>
    <label class="field">
        <span>Title</span>
        <input type="text" required placeholder="What needs doing?" bind:value={draft.title} bind:this={titleInput} />
    </label>

    <label class="field">
        <span>Description</span>
        <textarea rows="3" placeholder="Add details, links or notes" bind:value={draft.description}></textarea>
    </label>

    <div class="grid">
        <label class="field">
            <span>Status</span>
            <select bind:value={draft.statusId}>
                {#each statuses as status (status.id)}
                    <option value={status.id}>{status.name}</option>
                {/each}
            </select>
        </label>

        <label class="field">
            <span>Priority</span>
            <select bind:value={draft.priority}>
                {#each [...priorityOrder].reverse() as priority (priority)}
                    <option value={priority}>
                        {priority === "none" ? "None" : priorityName(priority)}
                    </option>
                {/each}
            </select>
        </label>

        <label class="field">
            <span>Assignee</span>
            <select bind:value={draft.assigneeId}>
                <option value="">Unassigned</option>
                {#if viewer}
                    <option value={viewer.id}>{viewer.displayName} (me)</option>
                {/if}
                {#if hasOtherAssignee}
                    <option value={draft.assigneeId}>Someone else</option>
                {/if}
            </select>
        </label>

        <label class="field">
            <span>Parent task</span>
            <select bind:value={draft.parentId}>
                <option value="">None</option>
                {#each parentChoices as task (task.id)}
                    <option value={task.id}>{task.title}</option>
                {/each}
            </select>
        </label>
    </div>

    <div class="field">
        <span>Tags</span>
        <TagsField bind:tagIds={draft.tagIds} />
    </div>

    <div class="schedule">
        <label class="field">
            <span>Starts</span>
            <input type="datetime-local" bind:value={draft.startsAt} />
        </label>

        <label class="field">
            <span>Duration</span>
            <span class="with-unit">
                <input type="number" min="0" step="0.5" placeholder="0" bind:value={draft.durationHours} />
                <span class="unit">hours</span>
            </span>
        </label>

        <div class="field ends">
            <span>Ends</span>
            <div class="readonly">
                <Clock size={14} aria-hidden="true" />
                {#if endText !== ""}
                    {endText}
                {:else}
                    <span class="hint">Worked out when you save</span>
                {/if}
            </div>
        </div>
    </div>
</div>

<style>
    .grid {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        column-gap: 0.75rem;
    }

    .wide .grid {
        grid-template-columns: repeat(4, minmax(0, 1fr));
    }

    .schedule {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 8rem;
        column-gap: 0.75rem;
    }

    .wide .schedule {
        grid-template-columns: minmax(0, 1fr) 8rem minmax(0, 1fr);
    }

    .ends {
        grid-column: 1 / -1;
    }

    .wide .ends {
        grid-column: auto;
    }

    .with-unit {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    /* .field > span makes a span a block label, so this one is reset to sit beside its input. */
    .field .with-unit .unit {
        display: inline;
        margin: 0;
    }

    .readonly {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        min-height: 2.375rem;
        padding: 0.5rem 0.625rem;
        border: 1px dashed var(--border);
        border-radius: var(--radius);
        color: var(--text-muted);
        font-size: var(--text-md);
    }

    .hint {
        color: var(--text-muted);
    }

    @media (max-width: 48rem) {
        .wide .grid {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }

        .wide .schedule {
            grid-template-columns: minmax(0, 1fr) 8rem;
        }

        .wide .ends {
            grid-column: 1 / -1;
        }
    }
</style>
