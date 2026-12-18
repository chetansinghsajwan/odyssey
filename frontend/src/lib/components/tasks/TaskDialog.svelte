<script lang="ts">
    import { beforeNavigate, goto } from "$app/navigation";
    import { page } from "$app/state";
    import { backdrop, dialog } from "#lib/motion.ts";
    import { board } from "#lib/session/current.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { closePanel } from "#lib/tasks/navigate.ts";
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

    /** Puts the keyboard inside the dialog when it opens, so Tab does not run on under the scrim. */
    function focusOnOpen(node: HTMLElement) {
        node.focus();
    }
</script>

<!-- The scrim and the dialog live while any task is open, so switching tasks swaps the content in
     place and only opening and closing animate. A press on the scrim closes, and an unsaved edit
     still asks first through the navigation guard above. -->
{#if panelTask}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div
        class="scrim"
        onpointerdown={(event) => event.target === event.currentTarget && void closePanel()}
        in:backdrop
        out:backdrop
    >
        <div
            class="dialog"
            class:editing={panel.kind === "edit"}
            role="dialog"
            aria-modal="true"
            aria-label={panel.kind === "edit" ? "Edit task" : "Task details"}
            tabindex="-1"
            use:focusOnOpen
            in:dialog
            out:dialog
        >
            {#key `${panelTask.id}:${panel.kind}`}
                {#if panel.kind === "edit"}
                    <TaskEdit task={panelTask} />
                {:else}
                    <TaskView task={panelTask} />
                {/if}
            {/key}
        </div>
    </div>
{/if}

<style>
    .scrim {
        position: fixed;
        inset: 0;
        z-index: 30;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 1.5rem;
        background: color-mix(in srgb, var(--text) 50%, transparent);
    }

    /* One size for every task, short or long: the parts inside scroll, not the dialog. */
    .dialog {
        width: min(100%, 60rem);
        height: min(100%, 46rem);
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        outline: none;
    }

    .dialog.editing {
        border-color: var(--accent);
    }

    @media (max-width: 48rem) {
        .scrim {
            padding: 0;
        }

        .dialog {
            width: 100%;
            height: 100%;
            border: 0;
            border-radius: 0;
        }
    }
</style>
