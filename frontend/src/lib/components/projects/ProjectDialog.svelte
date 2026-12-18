<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import Trash from "@lucide/svelte/icons/trash";
    import X from "@lucide/svelte/icons/x";
    import { onMount } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { backdrop, dialog as dialogMotion } from "#lib/motion.ts";
    import {
        draftFromProject,
        newProjectDraft,
        projectDraftToInput,
        type ProjectDraft,
        validateProjectDraft,
    } from "#lib/projects/draft.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { descendantProjectIds } from "#lib/projects/tree.ts";
    import type { Project } from "#lib/projects/projects.svelte.ts";
    import { board, session } from "#lib/session/current.ts";
    import { isSubmitShortcut } from "#lib/tasks/keys.ts";
    import ColorPicker from "../finance/ColorPicker.svelte";
    import DatePicker from "../DatePicker.svelte";
    import IconButton from "../IconButton.svelte";
    import Select from "../Select.svelte";

    let {
        project,
        onclose,
    }: {
        /** The project being edited, or undefined when creating one. */
        project?: Project;
        onclose: () => void;
    } = $props();

    // The dialog is made for one project, so it keeps its own copy of the starting fields.
    // svelte-ignore state_referenced_locally
    let draft = $state<ProjectDraft>(project ? draftFromProject(project) : newProjectDraft(session.user?.id ?? ""));

    /** The `updatedAt` the next save expects: the opened copy's, until a refused save reloads it. */
    // svelte-ignore state_referenced_locally
    let expectedUpdatedAt = $state(project?.updatedAt);

    let dialog = $state<HTMLDialogElement>();
    let form = $state<HTMLFormElement>();
    let message = $state<string | null>(null);
    let isSaving = $state(false);
    let isConfirmingDelete = $state(false);

    const statusOptions = [
        { value: "active", label: "Active" },
        { value: "archived", label: "Archived" },
    ] as const;

    /** The API has no members list yet, so the owner is nobody, the viewer, or whoever it already is. */
    const ownerOptions = $derived([
        { value: "", label: "No owner" },
        ...(session.user ? [{ value: session.user.id, label: `${session.user.displayName} (me)` }] : []),
        ...(draft.ownerId !== "" && draft.ownerId !== session.user?.id
            ? [{ value: draft.ownerId, label: "Someone else" }]
            : []),
    ]);

    /** The projects this one can sit inside: not itself and not one of its own sub-projects. */
    const parentOptions = $derived.by(() => {
        const blocked = project
            ? new Set([project.id, ...descendantProjectIds(project.id, projects.items)])
            : new Set<string>();

        return projectOptions(
            projects.items.filter((candidate) => !blocked.has(candidate.id)),
            { noneLabel: "No parent", keep: draft.parentId },
        );
    });

    onMount(() => {
        dialog?.showModal();
    });

    /** Creates the project, or saves the changes to it, then closes. */
    async function save(event: SubmitEvent) {
        event.preventDefault();

        message = validateProjectDraft(draft);
        if (message !== null) {
            return;
        }

        isSaving = true;

        const input = projectDraftToInput(draft, project);
        const answer = project
            ? await projects.update(project.id, { ...input, expectedUpdatedAt })
            : await projects.create(input);

        isSaving = false;

        if (!answer.ok) {
            message = answer.message;

            // A refusal reloads the list, so a second try replaces the newer copy on purpose.
            if (project) {
                expectedUpdatedAt = projects.byId.get(project.id)?.updatedAt ?? expectedUpdatedAt;
            }

            return;
        }

        onclose();
    }

    /** Deletes the project. Its tasks and transactions stay, so the lists that carry its ID are read again. */
    async function remove() {
        if (!project) {
            return;
        }

        isSaving = true;
        message = null;

        const answer = await projects.delete(project.id);

        isSaving = false;

        if (!answer.ok) {
            message = answer.message;
            isConfirmingDelete = false;

            return;
        }

        void board.reload();
        if (finance.state === "ready") {
            void finance.loadMonth();
        }

        onclose();
    }

    /** Submits the form with Ctrl+Enter, or Cmd+Enter on a Mac, from any field. */
    function onkeydown(event: KeyboardEvent) {
        if (isSubmitShortcut(event)) {
            event.preventDefault();
            form?.requestSubmit();
        }
    }
</script>

<!-- The native backdrop cannot be animated, so this dim layer fades instead and the native one is clear. -->
<div class="scrim" in:backdrop out:backdrop></div>

<!-- Esc is the dialog's own cancel event. A click on the backdrop lands on the dialog itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
    bind:this={dialog}
    aria-labelledby="project-dialog-title"
    in:dialogMotion
    out:dialogMotion
    oncancel={(event) => {
        event.preventDefault();
        onclose();
    }}
    onclick={(event) => {
        if (event.target === dialog) {
            onclose();
        }
    }}
>
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <form bind:this={form} class="form" novalidate onsubmit={save} {onkeydown}>
        <header class="head">
            <h2 id="project-dialog-title">{project ? "Edit project" : "New project"}</h2>
            <kbd>Esc</kbd>
            <IconButton icon={X} label="Close" hint="Esc" onclick={onclose} />
        </header>

        <div class="body">
            <label class="field">
                <span>Name</span>
                <input type="text" autocomplete="off" required bind:value={draft.name} />
            </label>

            <label class="field">
                <span>Description</span>
                <textarea rows="3" placeholder="What is this project for?" bind:value={draft.description}></textarea>
            </label>

            <div class="row">
                <label class="field">
                    <span>Status</span>
                    <Select options={[...statusOptions]} bind:value={draft.status} />
                </label>

                <label class="field">
                    <span>Owner</span>
                    <Select options={ownerOptions} bind:value={draft.ownerId} />
                </label>
            </div>

            <label class="field">
                <span>Sits inside</span>
                <Select options={parentOptions} bind:value={draft.parentId} />
            </label>

            <div class="row">
                <label class="field">
                    <span>Starts</span>
                    <DatePicker label="Starts" max={draft.endsOn} bind:value={draft.startsOn} />
                </label>

                <label class="field">
                    <span>Ends</span>
                    <DatePicker label="Ends" min={draft.startsOn} bind:value={draft.endsOn} />
                </label>
            </div>

            <div class="field">
                <span>Color</span>
                <ColorPicker value={draft.colorIndex} onchange={(index) => (draft.colorIndex = index)} />
            </div>

            {#if message}
                <p class="form-error" role="alert">{message}</p>
            {/if}
        </div>

        <footer class="foot">
            {#if project}
                {#if isConfirmingDelete}
                    <span class="ask">Delete this project? Its tasks and transactions stay, without a project.</span>
                    <IconButton icon={Check} label="Delete project" kind="danger" disabled={isSaving} onclick={remove} />
                    <IconButton icon={X} label="Cancel" onclick={() => (isConfirmingDelete = false)} />
                {:else}
                    <IconButton
                        icon={Trash}
                        label="Delete project"
                        kind="danger"
                        disabled={isSaving}
                        onclick={() => (isConfirmingDelete = true)}
                    />
                {/if}
            {/if}

            <span class="grow"></span>

            <IconButton
                icon={Check}
                label={project ? "Save project" : "Create project"}
                hint="Ctrl+Enter"
                kind="primary"
                type="submit"
                disabled={isSaving}
            />
        </footer>
    </form>
</dialog>

<style>
    dialog {
        width: min(32rem, calc(100% - 2rem));
        max-height: calc(100dvh - 2rem);
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
    }

    .scrim {
        position: fixed;
        inset: 0;
        z-index: 30;
        background: color-mix(in srgb, var(--bg) 70%, transparent);
    }

    dialog::backdrop {
        background: transparent;
    }

    .form {
        display: flex;
        flex-direction: column;
        max-height: calc(100dvh - 2rem);
    }

    .head,
    .foot {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1.25rem;
    }

    .head {
        border-bottom: 1px solid var(--border);
    }

    .foot {
        flex-wrap: wrap;
        border-top: 1px solid var(--border);
    }

    h2 {
        flex: 1;
        margin: 0;
        font-size: var(--text-base);
    }

    kbd {
        padding: 0 0.3rem;
        border: 1px solid var(--border);
        border-radius: 5px;
        color: var(--text-muted);
        font: inherit;
        font-size: var(--text-2xs);
        font-weight: 500;
    }

    @media (pointer: coarse) {
        kbd {
            display: none;
        }
    }

    .body {
        display: flex;
        flex-direction: column;
        gap: 0.875rem;
        padding: 1.125rem 1.25rem;
        overflow-y: auto;
    }

    .field {
        margin-bottom: 0;
    }

    .row {
        display: flex;
        gap: 0.75rem;
    }

    .row > :global(*) {
        flex: 1;
        min-width: 0;
    }

    .ask {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .grow {
        flex: 1;
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }

    @media (max-width: 48rem) {
        dialog {
            width: 100%;
            max-width: none;
            height: 100dvh;
            max-height: none;
            border: 0;
            border-radius: 0;
        }

        .form {
            height: 100dvh;
            max-height: none;
        }

        .body {
            flex: 1;
        }

        .row {
            flex-direction: column;
        }
    }
</style>
