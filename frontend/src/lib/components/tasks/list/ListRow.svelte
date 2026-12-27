<script lang="ts">
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import Check from "@lucide/svelte/icons/check";
    import { rightClick } from "#lib/context-menu/action.ts";
    import { taskMenu } from "#lib/tasks/menu.ts";
    import Flag from "@lucide/svelte/icons/flag";
    import Link from "@lucide/svelte/icons/link";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { formatDay, formatHours } from "#lib/tasks/format.ts";
    import { priorityColor, priorityName } from "#lib/tasks/grouping.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { isDone, isOverdue, statusAfterTick } from "#lib/tasks/status.ts";
    import { tagsByIds } from "#lib/tasks/tags.ts";
    import { subtaskProgress } from "#lib/tasks/tree.ts";
    import ProjectBadge from "../../projects/ProjectBadge.svelte";
    import Avatar from "../Avatar.svelte";
    import TagChip from "../TagChip.svelte";

    let {
        task,
        isSelected,
        isPicked,
        now,
        onclickrow,
    }: {
        task: Task;
        isSelected: boolean;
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
    const taskTags = $derived(tagsByIds(board.tags, task.tagIds));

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
    use:rightClick={() => taskMenu(task)}
    class:selected={isSelected}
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
        <button class="name" class:done type="button" onclick={(event) => { event.stopPropagation(); onclickrow(event, task); }}>
            {task.title}
        </button>
        <ProjectBadge projectId={task.projectId} />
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

    <span class="meta">
    <span class="priority" style:color={priorityColor(task.priority)}>
        {#if task.priority !== "none"}
            <Flag size={14} aria-hidden="true" />
            <span class="priority-name">{priorityName(task.priority)}</span>
        {/if}
    </span>

    <span class="who"><Avatar {assignee} /></span>

    <span class="tags">
        {#each taskTags as tag (tag.id)}
            <TagChip name={tag.name} color={tag.color} />
        {/each}
    </span>

    <span class="date starts">{formatDay(task.startsAt)}</span>
    <span class="date ends" class:overdue>
        {#if task.endsAt}
            <CalendarDays class="date-icon" size={12} aria-hidden="true" />
            {formatDay(task.endsAt)}
        {/if}
    </span>
    <span class="hours">{formatHours(task.durationHours)}{task.durationHours === undefined ? "" : "h"}</span>
    </span>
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

    /* The line the rings sit on. */
    .row::before {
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

    /* On a wide screen the details are cells of the row's grid, as if there were no wrapper. */
    .meta {
        display: contents;
    }

    .title {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        min-width: 0;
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

    .date,
    .hours {
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
    }

    .ends :global(.date-icon) {
        display: none;
    }

    .date.overdue {
        color: var(--red);
        font-weight: 600;
    }

    .hours {
        text-align: right;
    }

    /*
     * On a phone a row is flat, like a to-do app: a circle, the title, a small due date under it
     * and the priority flag at the end. The rest is in the task's panel.
     */
    @media (max-width: 48rem) {
        .row {
            grid-template-columns: 2rem minmax(0, 1fr) auto;
            grid-template-areas:
                "tick title priority"
                ". due .";
            align-items: center;
            gap: 0.125rem 0.5rem;
            height: auto;
            min-height: 3.5rem;
            padding: 0.5rem 1rem;
        }

        .row::before,
        .title > :not(.name):not(.pick),
        .who,
        .tags,
        .starts,
        .hours,
        .priority-name,
        .date:empty {
            display: none;
        }

        .row :global(.tick-box) {
            grid-area: tick;
        }

        .meta {
            display: contents;
        }

        .title {
            grid-area: title;
        }

        .name {
            display: -webkit-box;
            overflow: hidden;
            font-size: var(--text-base);
            line-height: 1.3;
            white-space: normal;
            -webkit-box-orient: vertical;
            -webkit-line-clamp: 2;
            line-clamp: 2;
        }

        .priority {
            grid-area: priority;
        }

        .ends :global(.date-icon) {
            display: block;
        }

        .ends {
            display: inline-flex;
            grid-area: due;
            align-items: center;
            gap: 0.25rem;
            font-size: var(--text-xs);
        }
    }
</style>
