<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import Flag from "@lucide/svelte/icons/flag";
    import Link from "@lucide/svelte/icons/link";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { dependencyLinesOf, describeDependency } from "#lib/tasks/dependencies.ts";
    import { formatDayAndTime, formatHours, formatWhen } from "#lib/tasks/format.ts";
    import { priorityColor, priorityName } from "#lib/tasks/grouping.ts";
    import { closePanel, editTask, openTask } from "#lib/tasks/navigate.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { isDone, statusAfterTick, statusTone, toneColor } from "#lib/tasks/status.ts";
    import { subtaskProgress } from "#lib/tasks/tree.ts";
    import Avatar from "./Avatar.svelte";
    import PanelShell from "./PanelShell.svelte";

    let { task }: { task: Task } = $props();

    const status = $derived(board.statuses.find((entry) => entry.id === task.statusId));
    const statusColor = $derived(toneColor(statusTone(status)));
    const parent = $derived(task.parentId ? board.taskById(task.parentId) : undefined);
    const assignee = $derived(assigneeOf(task, session.user));
    const subtasks = $derived(board.subtasksOf(task.id));
    const progress = $derived(subtaskProgress(task.id, board.tasks, board.statuses));
    const lines = $derived(dependencyLinesOf(task.id, board.dependencies));
    const tagNames = $derived(
        task.tagIds
            .map((tagId) => board.tags.find((tag) => tag.id === tagId)?.name)
            .filter((name): name is string => name !== undefined),
    );
    const crumb = $derived(
        ["Tasks", parent?.title, task.title].filter((part): part is string => part !== undefined).join(" / "),
    );

    /** Ticks or unticks a sub-task by moving it to a done or to-do status. */
    async function tick(subtask: Task) {
        const target = statusAfterTick(subtask, board.statuses);
        if (target) {
            await board.moveTask(subtask, target.id);
        }
    }

    /** Asks before removing the task, because its sub-tasks go with it. */
    async function remove() {
        const warning = subtasks.length > 0 ? " and its sub-tasks" : "";

        if (!confirm(`Delete "${task.title}"${warning}? This cannot be undone.`)) {
            return;
        }

        if (await board.deleteTask(task.id)) {
            await closePanel();
        }
    }
</script>

<PanelShell {crumb}>
    {#snippet actions()}
        <button class="button button-quiet small" type="button" onclick={() => editTask(task.id)}>
            <Pencil size={14} aria-hidden="true" />
            Edit
        </button>
    {/snippet}

    <div class="head">
        <h2>{task.title}</h2>

        <div class="badges">
            {#if status}
                <span class="badge" style:border-color={statusColor} style:color={statusColor}>
                    <span class="dot" style:background={statusColor}></span>
                    {status.name}
                </span>
            {/if}
            {#if task.priority !== "none"}
                <span class="badge" style:border-color={priorityColor(task.priority)} style:color={priorityColor(task.priority)}>
                    <Flag size={12} aria-hidden="true" />
                    {priorityName(task.priority)}
                </span>
            {/if}
            {#each tagNames as name (name)}
                <span class="tag">{name}</span>
            {/each}
        </div>
    </div>

    <dl class="meta">
        <dt>Assignee</dt>
        <dd>
            <Avatar {assignee} />
            {assignee?.name ?? "Unassigned"}
        </dd>

        <dt>Starts</dt>
        <dd>{task.startsAt ? formatDayAndTime(task.startsAt) : "Not scheduled"}</dd>

        <dt>Duration</dt>
        <dd>
            {task.durationHours === undefined
                ? "Not set"
                : `${formatHours(task.durationHours)} working hours`}
        </dd>

        <dt>Ends</dt>
        <dd>
            {task.endsAt ? formatDayAndTime(task.endsAt) : "Not scheduled"}
            {#if task.endsAt}
                <span class="calc">
                    {task.isEndPinned ? "fixed by you" : "worked out from your working hours"}
                </span>
            {/if}
        </dd>
    </dl>

    {#if task.description !== ""}
        <section class="section">
            <h3>Description</h3>
            <p class="description">{task.description}</p>
        </section>
    {/if}

    {#if subtasks.length > 0}
        <section class="section">
            <h3>
                <ListChecks size={13} aria-hidden="true" />
                Sub-tasks
                <span class="light">{progress.done} of {progress.total}</span>
            </h3>
            <div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax={progress.total} aria-valuenow={progress.done} aria-label="Sub-tasks done">
                <i style:width="{(progress.done / progress.total) * 100}%"></i>
            </div>
            {#each subtasks as subtask (subtask.id)}
                {@const done = isDone(subtask, board.statuses)}
                <div class="line">
                    <button
                        class="box"
                        class:done
                        type="button"
                        role="checkbox"
                        aria-checked={done}
                        aria-label={done ? "Mark {subtask.title} as not done" : "Mark {subtask.title} as done"}
                        onclick={() => tick(subtask)}
                    >
                        {#if done}
                            <Check size={11} strokeWidth={3} aria-hidden="true" />
                        {/if}
                    </button>
                    <button class="link-title" class:done-title={done} type="button" onclick={() => openTask(subtask.id)}>
                        {subtask.title}
                    </button>
                </div>
            {/each}
        </section>
    {/if}

    {#if lines.length > 0}
        <section class="section">
            <h3>
                <Link size={13} aria-hidden="true" />
                Dependencies
            </h3>
            {#each lines as line (line.dependency.id)}
                <div class="line">
                    <span class="kind">{line.direction === "waits-for" ? "Waits for" : "Blocks"}</span>
                    <button class="link-title" type="button" onclick={() => openTask(line.otherTaskId)}>
                        {board.taskById(line.otherTaskId)?.title ?? "(deleted task)"}
                    </button>
                    <span class="kind push">{describeDependency(line.dependency)}</span>
                </div>
            {/each}
        </section>
    {/if}

    {#if board.message}
        <p class="form-error" role="alert">{board.message}</p>
    {/if}

    {#snippet footer()}
        <button class="button button-danger small" type="button" onclick={remove}>
            <Trash size={14} aria-hidden="true" />
            Delete
        </button>
        <span class="grow"></span>
        <span class="hint">
            Created {formatWhen(task.createdAt, new Date())}, updated {formatWhen(task.updatedAt, new Date())}
        </span>
    {/snippet}
</PanelShell>

<style>
    .small {
        padding: 0.3125rem 0.625rem;
        font-size: 0.8125rem;
        font-weight: 500;
    }

    .head {
        display: flex;
        flex-direction: column;
        gap: 0.625rem;
    }

    h2 {
        margin: 0;
        font-size: 1.25rem;
        overflow-wrap: anywhere;
    }

    .badges {
        display: flex;
        flex-wrap: wrap;
        gap: 0.5rem;
    }

    .badge {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 1px 0.625rem;
        border: 1px solid var(--border);
        border-radius: 999px;
        font-size: 0.75rem;
    }

    .dot {
        width: 8px;
        height: 8px;
        border-radius: 999px;
    }

    .tag {
        padding: 0 0.5rem;
        border: 1px solid var(--purple);
        border-radius: 999px;
        color: var(--purple);
        font-size: 0.75rem;
    }

    .meta {
        display: grid;
        grid-template-columns: 6rem 1fr;
        gap: 0.5rem 0.75rem;
        align-items: center;
        margin: 0;
        font-size: 0.8125rem;
    }

    dt {
        color: var(--text-muted);
    }

    dd {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
        margin: 0;
    }

    .calc,
    .hint {
        color: var(--text-muted);
        font-size: 0.75rem;
    }

    .section {
        display: flex;
        flex-direction: column;
        gap: 0.375rem;
    }

    h3 {
        display: flex;
        align-items: center;
        gap: 0.375rem;
        margin: 0;
        color: var(--text-muted);
        font-size: 0.75rem;
        font-weight: 600;
    }

    .light {
        font-weight: 400;
    }

    .description {
        margin: 0;
        font-size: 0.8125rem;
        white-space: pre-wrap;
        overflow-wrap: anywhere;
    }

    .progress {
        height: 4px;
        overflow: hidden;
        border-radius: 999px;
        background: var(--border);
    }

    .progress i {
        display: block;
        height: 100%;
        background: var(--green);
    }

    .line {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.3125rem 0;
        font-size: 0.8125rem;
    }

    .box {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 1rem;
        height: 1rem;
        padding: 0;
        border: 1.5px solid var(--border);
        border-radius: 5px;
        background: transparent;
        color: var(--accent-text);
        cursor: pointer;
    }

    .box.done {
        border-color: var(--green);
        background: var(--green);
    }

    .link-title {
        min-width: 0;
        padding: 0;
        border: 0;
        background: none;
        color: var(--text);
        text-align: left;
        cursor: pointer;
    }

    .link-title:hover {
        color: var(--accent);
    }

    .done-title {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .kind {
        flex: none;
        padding: 0 0.375rem;
        border: 1px solid var(--border);
        border-radius: 6px;
        color: var(--text-muted);
        font-size: 0.6875rem;
    }

    .push {
        margin-left: auto;
    }

    .grow {
        flex: 1;
    }
</style>
