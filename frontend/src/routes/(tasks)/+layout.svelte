<script lang="ts">
    import { beforeNavigate, goto } from "$app/navigation";
    import { page } from "$app/state";
    import CreateDialog from "#lib/components/tasks/CreateDialog.svelte";
    import TaskEdit from "#lib/components/tasks/TaskEdit.svelte";
    import TasksHeader from "#lib/components/tasks/TasksHeader.svelte";
    import TaskView from "#lib/components/tasks/TaskView.svelte";
    import { fade } from "svelte/transition";
    import { ms, panel as panelSlide, quick } from "#lib/motion.ts";
    import { board } from "#lib/session/current.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { isNewTaskShortcut } from "#lib/tasks/keys.ts";
    import { closePanel, openCreateDialog } from "#lib/tasks/navigate.ts";
    import { parsePanel, withPanel } from "#lib/tasks/route.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    const panel = $derived(parsePanel(page.url.searchParams));
    const panelTask = $derived(
        panel.kind === "view" || panel.kind === "edit" ? board.taskById(panel.taskId) : undefined,
    );

    // Ask before a navigation, such as Cancel, Escape, another view or the back button, throws
    // away an edit form with unsaved changes. A tab close or reload gets the browser's own prompt.
    beforeNavigate(({ cancel, type }) => {
        if (!editGuard.isDirty) {
            return;
        }

        if (type === "leave") {
            cancel();

            return;
        }

        if (!confirm(editGuard.question)) {
            cancel();
        }
    });

    // A link to a task that no longer exists, such as one deleted elsewhere, opens nothing.
    $effect(() => {
        const isMissing =
            (panel.kind === "view" || panel.kind === "edit") &&
            board.state === "ready" &&
            panelTask === undefined;

        if (isMissing) {
            void goto(`${page.url.pathname}${withPanel(page.url.searchParams, { kind: "none" })}`, {
                replace: true,
                reset: false,
            });
        }
    });

    /**
     * How the panel arrives and leaves: it slides in from the right beside the view. On phones it
     * is a fixed sheet, and a moving wrapper would pull it off its place, so it fades there.
     */
    function slot(node: Element) {
        const isPhone = window.matchMedia("(max-width: 48rem)").matches;

        return isPhone ? fade(node, { duration: ms(quick) }) : panelSlide(node);
    }

    /** Handles the page-wide keys: N opens the create dialog, Escape closes the panel or dialog. */
    function onkeydown(event: KeyboardEvent) {
        if (board.state !== "ready" || event.defaultPrevented) {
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
        <div class="view">
            {@render children()}
        </div>

        <!-- The slot lives while any task is open, so switching tasks swaps the panel in place
             and only opening and closing move it. -->
        {#if panelTask}
            <div class="slot" in:slot out:slot>
                {#key `${panelTask.id}:${panel.kind}`}
                    {#if panel.kind === "edit"}
                        <TaskEdit task={panelTask} />
                    {:else}
                        <TaskView task={panelTask} />
                    {/if}
                {/key}
            </div>
        {/if}
    </div>

    {#if panel.kind === "new"}
        <CreateDialog />
    {/if}
{/if}

<style>
    .work {
        display: flex;
        align-items: flex-start;
        gap: 1rem;
    }

    .view {
        flex: 1;
        min-width: 0;
    }

    /* Carries the panel's motion. It stretches so the panel can stay in view as the page scrolls. */
    .slot {
        display: flex;
        flex: none;
        align-items: flex-start;
        align-self: stretch;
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
