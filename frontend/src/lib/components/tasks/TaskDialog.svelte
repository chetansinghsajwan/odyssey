<script lang="ts">
    import { beforeNavigate, goto } from "$app/navigation";
    import { page } from "$app/state";
    import { board } from "#lib/session/current.ts";
    import { editGuard } from "#lib/tasks/edit-guard.svelte.ts";
    import { closePanel } from "#lib/tasks/navigate.ts";
    import { parsePanel, withPanel } from "#lib/tasks/route.ts";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";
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
</script>

<!-- The dialog lives while any task is open, so switching tasks swaps the content in place. A press
     outside closes, and an unsaved edit still asks first through the navigation guard above. -->
{#if panelTask}
    <Dialog
        onclose={closePanel}
        label={panel.kind === "edit" ? "Edit task" : "Task details"}
        width="min(100% - 3rem, 62.5rem)"
        height="min(100% - 3rem, 48.75rem)"
        sheet
        dismissOnOutside
        handlesEscape={false}
    >
        {#key `${panelTask.id}:${panel.kind}`}
            {#if panel.kind === "edit"}
                <TaskEdit task={panelTask} />
            {:else}
                <TaskView task={panelTask} />
            {/if}
        {/key}
    </Dialog>
{/if}

