<script lang="ts">
    import { page } from "$app/state";
    import Board from "@odyssey/mochi/components/Board.svelte";
    import BoardColumn from "@odyssey/mochi/components/BoardColumn.svelte";
    import { columnWidth } from "#lib/board/current.ts";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board } from "#lib/session/current.ts";
    import TaskCard from "#lib/components/TaskCard.svelte";
    import TaskFilters from "#lib/components/tasks/TaskFilters.svelte";
    import { openTask } from "#lib/tasks/navigate.ts";
    import { quickAdd } from "#lib/tasks/quick-add-current.ts";
    import { parsePanel } from "#lib/tasks/route.ts";
    import { shownCardsIn } from "#lib/tasks/shown.ts";
    import type { Status, Task } from "#lib/board/board.svelte.ts";

    const panel = $derived(parsePanel(page.url.searchParams));

    /** Opens the panel of a task. */
    function open(task: Task) {
        void openTask(task.id);
    }

    /** Adds a task with the typed title to a column. The card shows as pending until it is saved. */
    async function add(status: Status, title: string): Promise<boolean> {
        return Boolean(await board.createTask(quickAdd({ title, statusId: status.id })));
    }

    /** Moves a dropped card to a column. Dropping one of the picked cards moves all of them. */
    async function drop(status: Status, taskId: string) {
        const task = board.taskById(taskId);

        if (!task || board.isPending(task.id)) {
            return;
        }

        if (taskSelection.has(task.id) && taskSelection.size > 1) {
            const moving = taskSelection.ids.filter((id) => board.taskById(id)?.statusId !== status.id);

            if (moving.length > 0) {
                await board.bulkUpdateTasks(moving, { statusId: status.id });
            }

            return;
        }

        if (task.statusId !== status.id) {
            await board.moveTask(task, status.id);
        }
    }
</script>

<svelte:head>
    <title>Board - Odyssey</title>
</svelte:head>

<div class="filters">
    <TaskFilters />
</div>

<!-- The task panel offers a status menu as the way to move a card without dragging. -->
<div class="room">
    <Board columnWidth="{columnWidth.rem}rem">
        {#each board.statuses as status (status.id)}
            <BoardColumn
                title={status.name}
                items={shownCardsIn(status.id)}
                emptyText="No tasks here. Drag one in or add one below."
                addText="Add a task"
                ondrop={(id) => drop(status, id)}
                onadd={(title) => add(status, title)}
            >
                {#snippet card(task)}
                    <TaskCard {task} onopen={open} />
                {/snippet}
            </BoardColumn>
        {/each}
    </Board>
</div>

{#if board.message && panel.kind === "none"}
    <p class="form-error" role="alert">{board.message}</p>
{/if}

<style>
    .filters {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }

    /* The board sits under the page title, so the title scrolls away first and then the board fills the screen. */
    .room {
        display: contents;
        --board-height: calc(100dvh - var(--bar-height) - var(--space-24));
        --board-max-height: var(--work-height);
    }
</style>
