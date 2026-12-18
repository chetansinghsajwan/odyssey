<script lang="ts">
    import BulkTaskBar from "#lib/components/tasks/BulkTaskBar.svelte";
    import CreateDialog from "#lib/components/tasks/CreateDialog.svelte";
    import TaskSidePanel from "#lib/components/tasks/TaskSidePanel.svelte";
    import TasksHeader from "#lib/components/tasks/TasksHeader.svelte";
    import { onDestroy } from "svelte";
    import { leave, period } from "#lib/motion.ts";
    import { taskSelection } from "#lib/selection/current.ts";
    import { board } from "#lib/session/current.ts";
    import { isNewTaskShortcut } from "#lib/tasks/keys.ts";
    import { closePanel, openCreateDialog } from "#lib/tasks/navigate.ts";
    import { parsePanel } from "#lib/tasks/route.ts";
    import { page } from "$app/state";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    const panel = $derived(parsePanel(page.url.searchParams));

    // A task that was removed is not picked any more.
    $effect(() => taskSelection.keep(board.tasks.map((task) => task.id)));

    onDestroy(() => taskSelection.clear());

    /** Handles the page-wide keys: N opens the create dialog, Escape closes the panel or dialog. */
    function onkeydown(event: KeyboardEvent) {
        if (board.state !== "ready" || event.defaultPrevented) {
            return;
        }

        if (event.key === "Escape" && taskSelection.size > 0) {
            event.preventDefault();
            taskSelection.clear();

            return;
        }

        if (event.key === "Escape" && panel.kind !== "none") {
            event.preventDefault();
            void closePanel();

            return;
        }

        if (panel.kind !== "new" && isNewTaskShortcut(event)) {
            event.preventDefault();
            void openCreateDialog();
        }
    }
</script>

<svelte:window {onkeydown} />

<TasksHeader />

{#if board.state === "loading" || board.state === "idle"}
    <p role="status">Loading the tasks…</p>
{:else if board.state === "failed"}
    <div class="card">
        <p class="form-error" role="alert">{board.message}</p>
        <button class="button" type="button" onclick={() => board.load()}>Try again</button>
    </div>
{:else}
    <div class="work">
        <div class="view stage">
            {#key page.url.pathname}
                <div class="page" in:period out:leave>
                    {@render children()}
                </div>
            {/key}
        </div>

        <TaskSidePanel />
    </div>

    {#if panel.kind === "new"}
        <CreateDialog />
    {/if}

    {#if taskSelection.size > 0}
        <BulkTaskBar />
    {/if}
{/if}

<style>
    /* The room left under the header: the board and the panel scroll inside it, not the page. */
    .work {
        --work-height: calc(100dvh - 5.75rem);
        display: flex;
        align-items: flex-start;
        gap: 1rem;
    }

    .view {
        flex: 1;
        min-width: 0;
    }

    @media (max-width: 48rem) {
        .work {
            flex-direction: column;
            gap: 0;
        }

        .view {
            width: 100%;
        }
    }
</style>
