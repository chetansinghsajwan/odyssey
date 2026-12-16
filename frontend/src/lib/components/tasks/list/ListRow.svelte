<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import Flag from "@lucide/svelte/icons/flag";
    import Link from "@lucide/svelte/icons/link";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { formatDay, formatHours } from "#lib/tasks/format.ts";
    import { priorityColor, priorityName } from "#lib/tasks/grouping.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { isDone, isOverdue, statusAfterTick, statusTone, toneColor } from "#lib/tasks/status.ts";
    import { subtaskProgress } from "#lib/tasks/tree.ts";
    import Avatar from "../Avatar.svelte";

    let {
        task,
        isSelected,
        isCompact,
        isPicked,
        now,
        onclickrow,
    }: {
        task: Task;
        isSelected: boolean;
        isCompact: boolean;
        isPicked: boolean;
        now: Date;
        onclickrow: (event: MouseEvent, task: Task) => void;
    } = $props();

    const done = $derived(isDone(task, board.statuses));
    const overdue = $derived(isOverdue(task, board.statuses, now));
    const assignee = $derived(assigneeOf(task, session.user));
    const progress = $derived(subtaskProgress(task.id, board.tasks, board.statuses));
    const dependencyCount = $derived(
        board.dependencies.filter(
            (dependency) => dependency.predecessorId === task.id || dependency.successorId === task.id,
        ).length,
    );
    const tagNames = $derived(
        task.tagIds
            .map((tagId) => board.tags.find((tag) => tag.id === tagId)?.name)
            .filter((name): name is string => name !== undefined),
    );
    const dotColor = $derived(
        toneColor(statusTone(board.statuses.find((status) => status.id === task.statusId))),
    );

    /** Moves the task to the first done status, or back to the first to-do status. */
    async function tick(event: MouseEvent) {
        event.stopPropagation();

        const target = statusAfterTick(task, board.statuses);
        if (target) {
            await board.moveTask(task, target.id);
        }
    }
</script>

<!-- The title is the keyboard control, so the row itself only adds the larger mouse target. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
    class="row"
    class:selected={isSelected}
    class:compact={isCompact}
    class:picked={isPicked}
    onclick={(event) => onclickrow(event, task)}
>
    <button
        class="tick-box"
        class:done
        type="button"
        role="checkbox"
        aria-checked={done}
        aria-label={done ? "Mark {task.title} as not done" : "Mark {task.title} as done"}
        onclick={tick}
    >
        {#if done}
            <Check size={11} strokeWidth={3} aria-hidden="true" />
        {/if}
    </button>

    <span class="title">
        <button
            class="pick"
            type="button"
            role="checkbox"
            aria-checked={isPicked}
            aria-label="Select {task.title}"
            onclick={(event) => {
                event.stopPropagation();
                taskSelection.toggle(task.id);
            }}
        >
            {#if isPicked}
                <Check size={11} strokeWidth={3} aria-hidden="true" />
            {/if}
        </button>
        {#if isCompact}
            <span class="dot" style:background={dotColor}></span>
        {/if}
        <button class="name" class:done type="button" onclick={(event) => { event.stopPropagation(); onclickrow(event, task); }}>
            {task.title}
        </button>
        {#if progress.total > 0}
            <span class="count" title="Sub-tasks done">
                <ListChecks size={13} aria-hidden="true" />
                {progress.done}/{progress.total}
            </span>
        {/if}
        {#if dependencyCount > 0}
            <span class="count" title="Dependencies">
                <Link size={13} aria-hidden="true" />
                {dependencyCount}
            </span>
        {/if}
    </span>

    <span class="priority" style:color={priorityColor(task.priority)}>
        {#if task.priority !== "none"}
            <Flag size={14} aria-hidden="true" />
            {priorityName(task.priority)}
        {/if}
    </span>

    <span class="who"><Avatar {assignee} /></span>

    <span class="tags">
        {#each tagNames as name (name)}
            <span class="tag">{name}</span>
        {/each}
    </span>

    <span class="date starts">{formatDay(task.startsAt)}</span>
    <span class="date ends" class:overdue>{formatDay(task.endsAt)}</span>
    <span class="hours">{formatHours(task.durationHours)}{task.durationHours === undefined ? "" : "h"}</span>
</div>

<style>
    .row {
        position: relative;
        display: grid;
        user-select: none;
        grid-template-columns: var(--list-columns);
        align-items: center;
        gap: 0.75rem;
        height: 2.5rem;
        padding: 0 1rem;
        border-bottom: 1px solid var(--border);
        cursor: pointer;
    }

    /* The line the rings sit on. Compact rows have no ring, so no line. */
    .row:not(.compact)::before {
        position: absolute;
        top: 0;
        bottom: 0;
        left: calc(1.5rem - 0.75px);
        width: 1.5px;
        background: var(--border);
        content: "";
    }

    .row.picked {
        background: color-mix(in srgb, var(--accent) 12%, transparent);
    }

    .row:hover {
        background: color-mix(in srgb, var(--text) 4%, transparent);
    }

    .row.selected {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
    }

    .row.compact {
        grid-template-columns: var(--list-columns-compact);
        gap: 0.625rem;
        padding: 0 0.875rem;
        font-size: var(--text-sm);
    }

    .row.compact.selected {
        position: relative;
        background: color-mix(in srgb, var(--accent) 12%, transparent);
    }

    .row.compact.selected::before {
        position: absolute;
        inset: 0 auto 0 0;
        width: 3px;
        background: var(--accent);
        content: "";
    }

    .row.compact .priority,
    .row.compact .tags,
    .row.compact .starts,
    .row.compact .hours,
    .row.compact .tick-box,
    .row.compact .count {
        display: none;
    }

    .row.compact .name {
        font-weight: inherit;
    }

    .row.compact.selected .name {
        font-weight: 600;
    }

    /* A checkbox to pick the row for a bulk edit, for touch screens where there is no shift-click. */
    .pick {
        display: none;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 1.25rem;
        height: 1.25rem;
        padding: 0;
        border: 1.5px solid var(--text-muted);
        border-radius: 50%;
        background: var(--surface);
        color: var(--accent-text);
        cursor: pointer;
    }

    .pick[aria-checked="true"] {
        border-color: var(--accent);
        background: var(--accent);
    }

    @media (pointer: coarse) {
        .pick {
            display: inline-flex;
        }
    }

    .title {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        min-width: 0;
    }

    .dot {
        flex: none;
        width: 8px;
        height: 8px;
        border-radius: 999px;
    }

    .name {
        min-width: 0;
        padding: 0;
        overflow: hidden;
        border: 0;
        background: none;
        color: var(--text);
        text-align: left;
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
    }

    .name.done {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .count {
        display: inline-flex;
        flex: none;
        align-items: center;
        gap: 0.25rem;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .priority {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        font-size: var(--text-sm);
    }

    .tags {
        display: flex;
        gap: 0.25rem;
        overflow: hidden;
    }

    .tag {
        padding: 0 0.5rem;
        border: 1px solid var(--purple);
        border-radius: 999px;
        color: var(--purple);
        font-size: var(--text-xs);
        white-space: nowrap;
    }

    .date,
    .hours {
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
    }

    .date.overdue {
        color: var(--red);
        font-weight: 600;
    }

    .hours {
        text-align: right;
    }

    .row.compact .date {
        text-align: right;
    }
</style>
