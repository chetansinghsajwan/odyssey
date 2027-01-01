<script lang="ts">
    import { Progress } from "bits-ui";
    import Check from "@lucide/svelte/icons/check";
    import CirclePlay from "@lucide/svelte/icons/circle-play";
    import CircleStop from "@lucide/svelte/icons/circle-stop";
    import Flag from "@lucide/svelte/icons/flag";
    import Link from "@lucide/svelte/icons/link";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import ListTree from "@lucide/svelte/icons/list-tree";
    import Pencil from "@lucide/svelte/icons/pencil";
    import X from "@lucide/svelte/icons/x";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Tag from "@lucide/svelte/icons/tag";
    import Timer from "@lucide/svelte/icons/timer";
    import User from "@lucide/svelte/icons/user";
    import { projectColor } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { projectPath } from "#lib/projects/tree.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { dependencyLinesOf, describeDependency } from "#lib/tasks/dependencies.ts";
    import { formatDayAndTime, formatHours, formatShortDate, formatWhen } from "#lib/tasks/format.ts";
    import { priorityColor, priorityName } from "#lib/tasks/grouping.ts";
    import { confirmDeleteTask } from "#lib/tasks/delete.ts";
    import { closePanel, editTask, openTask } from "#lib/tasks/navigate.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { isDone, isOverdue, statusAfterTick, statusTone, toneColor } from "#lib/tasks/status.ts";
    import { subtaskProgress } from "#lib/tasks/tree.ts";
    import { tagsByIds } from "#lib/tasks/tags.ts";
    import TagChip from "@odyssey/mochi/components/TagChip.svelte";
    import Avatar from "./Avatar.svelte";
    import Comments from "./Comments.svelte";
    import TaskLayout from "./TaskLayout.svelte";
    import DeleteMenu from "@odyssey/mochi/components/DeleteMenu.svelte";

    let { task }: { task: Task } = $props();

    const status = $derived(board.statuses.find((entry) => entry.id === task.statusId));
    const statusColor = $derived(toneColor(statusTone(status)));
    const project = $derived(task.projectId ? projects.byId.get(task.projectId) : undefined);
    const parent = $derived(task.parentId ? board.taskById(task.parentId) : undefined);
    const assignee = $derived(assigneeOf(task, session.user));
    const subtasks = $derived(board.subtasksOf(task.id));
    const progress = $derived(subtaskProgress(task.id, board.tasks, board.statuses));
    const lines = $derived(dependencyLinesOf(task.id, board.dependencies));
    const taskTags = $derived(tagsByIds(board.tags, task.tagIds));
    const isLate = $derived(isOverdue(task, board.statuses, new Date()));

    /** Ticks or unticks a sub-task by moving it to a done or to-do status. */
    async function tick(subtask: Task) {
        const target = statusAfterTick(subtask, board.statuses);
        if (target) {
            await board.moveTask(subtask, target.id);
        }
    }

    /** Asks before removing the task, because its sub-tasks go with it, and closes the dialog once it is gone. */
    async function remove() {
        if (await confirmDeleteTask(task)) {
            await closePanel();
        }
    }
</script>

<TaskLayout>
    {#snippet left()}
        <Button round icon={X} label="Close" onclick={closePanel} />
    {/snippet}

    {#snippet right()}
        <DeleteMenu label="Delete task" ondelete={remove} />
        <Button round icon={Pencil} label="Edit task" kind="primary" onclick={() => editTask(task.id)} />
    {/snippet}

    {#snippet title()}
        <h2>{task.title}</h2>
    {/snippet}

    {#snippet facts()}
        <div class="pills">
            {#if status}
                <span class="pill" style:border-color={statusColor} style:color={statusColor}>
                    <span class="dot" style:background={statusColor}></span>
                    {status.name}
                </span>
            {/if}
            {#if task.priority !== "none"}
                <span class="pill" style:border-color={priorityColor(task.priority)} style:color={priorityColor(task.priority)}>
                    <Flag size={13} aria-hidden="true" />
                    {priorityName(task.priority)}
                </span>
            {/if}
            {#if project}
                <span class="pill">
                    <span class="dot" style:background={projectColor(project.colorIndex)}></span>
                    {projectPath(project, projects.byId)}
                </span>
            {/if}
        </div>

        <dl class="facts-box">
            <div>
                <dt><User size={16} aria-hidden="true" />Assignee</dt>
                <dd>
                    <span class="who">
                        {assignee?.name ?? "Unassigned"}
                        <Avatar {assignee} size={26} />
                    </span>
                </dd>
            </div>

            {#if parent}
                <div>
                    <dt><ListTree size={16} aria-hidden="true" />Parent</dt>
                    <dd>
                        <button class="link" type="button" onclick={() => openTask(parent.id)}>{parent.title}</button>
                    </dd>
                </div>
            {/if}

            <div>
                <dt><Tag size={16} aria-hidden="true" />Tags</dt>
                <dd>
                    {#each taskTags as tag (tag.id)}
                        <TagChip name={tag.name} color={tag.color} />
                    {:else}
                        <span class="muted">No tags</span>
                    {/each}
                </dd>
            </div>

            <div>
                <dt><CirclePlay size={16} aria-hidden="true" />Starts</dt>
                <dd>{task.startsAt ? formatDayAndTime(task.startsAt) : "Not scheduled"}</dd>
            </div>

            <div>
                <dt><Timer size={16} aria-hidden="true" />Duration</dt>
                <dd>
                    {task.durationHours === undefined
                        ? "Not set"
                        : `${formatHours(task.durationHours)} working ${task.durationHours === 1 ? "hour" : "hours"}`}
                </dd>
            </div>

            <div>
                <dt><CircleStop size={16} aria-hidden="true" />Ends</dt>
                <dd>
                    {#if task.endsAt}
                        <span class="ends">
                            <span class:late={isLate}>{formatDayAndTime(task.endsAt)}{isLate ? " · overdue" : ""}</span>
                            <span class="muted small">
                                {task.isEndPinned ? "fixed by you" : "worked out from your working hours"}
                            </span>
                        </span>
                    {:else}
                        Not scheduled
                    {/if}
                </dd>
            </div>
        </dl>
    {/snippet}

    <section class="section">
        <h3>Description</h3>
        {#if task.description === ""}
            <p class="none">No description</p>
        {:else}
            <p class="description selectable">{task.description}</p>
        {/if}
    </section>

    <section class="section">
        <h3>
            <ListChecks size={16} aria-hidden="true" />
            Sub-tasks
            {#if progress.total > 0}
                <span class="light">{progress.done} of {progress.total}</span>
            {/if}
        </h3>
        {#if subtasks.length === 0}
            <p class="none">No sub-tasks</p>
        {:else}
            <Progress.Root class="subtask-progress" value={progress.done} max={progress.total} aria-label="Sub-tasks done">
                <i style:transform="scaleX({progress.done / progress.total})"></i>
            </Progress.Root>
            <div>
                {#each subtasks as subtask (subtask.id)}
                    {@const done = isDone(subtask, board.statuses)}
                    <div class="sub">
                        <button
                            class="tick"
                            class:done
                            type="button"
                            role="checkbox"
                            aria-checked={done}
                            aria-label={done ? `Mark as not done: ${subtask.title}` : `Mark as done: ${subtask.title}`}
                            onclick={() => tick(subtask)}
                        >
                            <span>
                                {#if done}
                                    <Check size={11} strokeWidth={3} aria-hidden="true" />
                                {/if}
                            </span>
                        </button>
                        <button class="sub-pill" type="button" onclick={() => openTask(subtask.id)}>
                            <span class="sub-title" class:done-title={done}>{subtask.title}</span>
                            {#if subtask.endsAt}
                                <span class="muted small">{formatShortDate(subtask.endsAt)}</span>
                            {/if}
                        </button>
                    </div>
                {/each}
            </div>
        {/if}
    </section>

    <section class="section">
        <h3>
            <Link size={16} aria-hidden="true" />
            Dependencies
        </h3>
        {#each lines as line (line.dependency.id)}
            <div class="dep">
                <span class="muted small">{line.direction === "waits-for" ? "Waits for" : "Blocks"}</span>
                <button class="link grow" type="button" onclick={() => openTask(line.otherTaskId)}>
                    {board.taskById(line.otherTaskId)?.title ?? "(deleted task)"}
                </button>
                <span class="muted small">{describeDependency(line.dependency).toLowerCase()}</span>
            </div>
        {:else}
            <p class="none">No dependencies</p>
        {/each}
    </section>

    <Comments {task} />

    {#if board.message}
        <p class="form-error" role="alert">{board.message}</p>
    {/if}

    <p class="stamp">
        Created {formatWhen(task.createdAt, new Date())}, updated {formatWhen(task.updatedAt, new Date())}
    </p>
</TaskLayout>

<style>
    .who {
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    .ends {
        display: flex;
        flex-direction: column;
        align-items: flex-end;
        gap: var(--space-1);
    }

    .late {
        color: var(--danger);
        font-weight: 600;
    }

    .muted {
        color: var(--text-muted);
    }

    .small {
        font-size: var(--text-sm);
    }

    .description {
        margin: 0;
        line-height: 1.5;
        white-space: pre-wrap;
        overflow-wrap: anywhere;
    }

    .sub {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-height: 2.75rem;
    }

    .sub-pill {
        display: flex;
        flex: 1;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        min-height: 2.25rem;
        padding: var(--space-1) var(--space-3);
        border: 0;
        border-radius: var(--radius);
        background: var(--field);
        color: var(--text);
        font-size: var(--text-md);
        text-align: left;
        cursor: pointer;
    }

    .sub-title {
        flex: 1;
        min-width: 0;
    }

    .done-title {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .dep {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-height: 2.75rem;
        font-size: var(--text-md);
    }

    .link {
        min-width: 0;
        padding: 0;
        border: 0;
        background: none;
        color: var(--accent);
        text-align: left;
        cursor: pointer;
    }

    @media (hover: hover) {
        .link:hover {
            color: var(--text);
        }
    }

    .grow {
        flex: 1;
    }

    .stamp {
        margin: var(--space-2) 0 0;
        padding-top: var(--space-4);
        border-top: 1px solid var(--border);
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-align: center;
    }
</style>
