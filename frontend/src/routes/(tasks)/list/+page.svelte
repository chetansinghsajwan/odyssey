<script lang="ts">
    import { page } from "$app/state";
    import ListTable from "#lib/components/tasks/list/ListTable.svelte";
    import ListToolbar from "#lib/components/tasks/list/ListToolbar.svelte";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { board, session } from "#lib/session/current.ts";
    import { matchesFilter } from "#lib/tasks/filters.ts";
    import { groupTasks } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { parsePanel } from "#lib/tasks/route.ts";

    const panel = $derived(parsePanel(page.url.searchParams));
    const selectedTaskId = $derived(
        panel.kind === "view" || panel.kind === "edit" ? panel.taskId : null,
    );

    // Sub-tasks stay inside their parent, so the list holds top-level tasks only.
    const shown = $derived(
        board.tasks.filter(
            (task) =>
                !task.parentId &&
                matchesFilter(task, listState.filter, {
                    viewerId: session.user?.id,
                    tags: board.tags,
                }),
        ),
    );
    const groups = $derived(groupTasks(shown, listState.groupBy, listState.sortBy, board.statuses));

    /** The moment overdue ends are measured against. */
    const now = new Date();

    /** Opens the panel of a task. */
    function open(task: Task) {
        void openTask(task.id);
    }
</script>

<svelte:head>
    <title>List - Odyssey</title>
</svelte:head>

<ListToolbar />

{#if groups.length === 0}
    <p class="empty">No tasks match. Clear a filter or press N to add one.</p>
{:else}
    <ListTable {groups} {selectedTaskId} {now} isCompact={panel.kind !== "none"} onopen={open} />
{/if}

<p class="hint">
    {shown.length}
    {shown.length === 1 ? "task" : "tasks"} shown. Sub-tasks stay inside their parent. Press N to add a task, click a
    row to open it.
</p>

<style>
    .empty {
        padding: 1.5rem;
        border: 1px dashed var(--border);
        border-radius: var(--radius-large);
        color: var(--text-muted);
        text-align: center;
    }

    .hint {
        max-width: 70ch;
        margin: 0.625rem 0 0;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }
</style>
