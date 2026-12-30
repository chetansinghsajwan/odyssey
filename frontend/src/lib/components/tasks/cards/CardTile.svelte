<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { rightClick } from "#lib/context-menu/action.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { formatDay } from "#lib/tasks/format.ts";
    import { priorityColor, priorityName } from "#lib/tasks/grouping.ts";
    import { taskMenu } from "#lib/tasks/menu.ts";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { isDone, isOverdue, statusAfterTick } from "#lib/tasks/status.ts";
    import Avatar from "../Avatar.svelte";

    let { task, now }: { task: Task; now: Date } = $props();

    const done = $derived(isDone(task, board.statuses));
    const overdue = $derived(isOverdue(task, board.statuses, now));
    const project = $derived(task.projectId ? projects.byId.get(task.projectId) : undefined);

    /** Moves the task to the first done status, or back to the first to-do status. */
    async function tick() {
        const target = statusAfterTick(task, board.statuses);
        if (target) {
            await board.moveTask(task, target.id);
        }
    }
</script>

<article use:rightClick={() => taskMenu(task)}>
    <div class="top">
        <div class="text">
            <button class="title" class:done type="button" onclick={() => openTask(task.id)}>{task.title}</button>
            {#if project || task.priority !== "none"}
                <span class="meta">
                    {project?.name ?? ""}
                    {#if project && task.priority !== "none"}
                        <span aria-hidden="true">·</span>
                    {/if}
                    {#if task.priority !== "none"}
                        <span style:color={priorityColor(task.priority)}>{priorityName(task.priority)} priority</span>
                    {/if}
                </span>
            {/if}
        </div>
        <button
            class="tick"
            class:done
            type="button"
            role="checkbox"
            aria-checked={done}
            aria-label={done ? `Mark as not done: ${task.title}` : `Mark as done: ${task.title}`}
            onclick={tick}
        >
            <span>
                {#if done}
                    <Check size={14} strokeWidth={3} aria-hidden="true" />
                {/if}
            </span>
        </button>
    </div>
    <div class="foot">
        <span class:overdue={overdue}>{task.endsAt ? `Due ${formatDay(task.endsAt)}` : "No due date"}</span>
        <Avatar assignee={assigneeOf(task, session.user)} size={28} />
    </div>
</article>

<style>
    article {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        padding: 1rem 1rem 0.75rem 1.25rem;
        border-radius: var(--radius-large);
        background: var(--surface);
        box-shadow: var(--shadow-card);
    }

    .top {
        display: flex;
        align-items: center;
        gap: 0.75rem;
    }

    .text {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: 0.25rem;
        min-width: 0;
    }

    .title {
        padding: 0;
        border: 0;
        background: none;
        color: var(--text);
        font-size: var(--text-md);
        font-weight: 500;
        line-height: 1.3;
        text-align: left;
        cursor: pointer;
    }

    .title:hover {
        color: var(--accent);
    }

    .title.done {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .meta {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.375rem;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .tick {
        display: flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 2.75rem;
        height: 2.75rem;
        padding: 0;
        border: 0;
        background: transparent;
        cursor: pointer;
    }

    .tick > span {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 1.5rem;
        height: 1.5rem;
        box-sizing: border-box;
        border: 1.5px solid var(--text-muted);
        border-radius: 50%;
        background: var(--surface);
        color: #ffffff;
    }

    .tick.done > span {
        border-color: var(--green);
        background: var(--green);
    }

    .foot {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.5rem;
        padding-top: 0.75rem;
        border-top: 1px solid var(--border);
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .overdue {
        color: var(--red);
        font-weight: 600;
    }
</style>
