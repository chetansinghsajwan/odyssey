<script lang="ts">
    import { cubicOut } from "svelte/easing";
    import { fade } from "svelte/transition";
    import { beforeNavigate, goto } from "$app/navigation";
    import { page } from "$app/state";
    import { ms, panel as panelSlide, quick } from "#lib/motion.ts";
    import { board } from "#lib/session/current.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { parsePanel, withPanel } from "#lib/tasks/route.ts";
    import TaskEdit from "./TaskEdit.svelte";
    import TaskView from "./TaskView.svelte";

    const panel = $derived(parsePanel(page.url.searchParams));
    const panelTask = $derived(
        (panel.kind === "view" || panel.kind === "edit") && !board.isPending(panel.taskId)
            ? board.taskById(panel.taskId)
            : undefined,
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

        return isPhone ? fade(node, { duration: ms(quick), easing: cubicOut }) : panelSlide(node);
    }
</script>

<!-- The slot lives while any task is open, so switching tasks swaps the panel in place and only
     opening and closing move it. The page that shows it puts it beside its own view. -->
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

<style>
    /* Carries the panel's motion. It stretches so the panel can stay in view as the page scrolls. */
    .slot {
        display: flex;
        flex: none;
        align-items: flex-start;
        align-self: stretch;
    }
</style>
