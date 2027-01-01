<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import Copy from "@lucide/svelte/icons/copy";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Plus from "@lucide/svelte/icons/plus";
    import Trash from "@lucide/svelte/icons/trash";
    import { rightClick } from "@odyssey/mochi/context-menu/action.ts";
    import { copyText } from "#lib/context-menu/clipboard.ts";
    import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
    import { onMount } from "svelte";
    import { flip } from "svelte/animate";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { formatDayMonth } from "@odyssey/mochi/dates.ts";
    import Avatar from "#lib/components/tasks/Avatar.svelte";
    import PageHeader from "@odyssey/mochi/components/PageHeader.svelte";
    import ProjectDialog from "#lib/components/projects/ProjectDialog.svelte";
    import { ms, quick } from "@odyssey/mochi/motion.ts";
    import { projectColor } from "#lib/projects/colors.ts";
    import { projectRows } from "#lib/projects/tree.ts";
    import { projects } from "#lib/projects/current.ts";
    import { ownerOf } from "#lib/projects/draft.ts";
    import type { Project } from "#lib/projects/projects.svelte.ts";
    import { board, session } from "#lib/session/current.ts";

    /** The dialog that is open: a project to edit, `new` for a new one, or null. */
    let open = $state<Project | "new" | null>(null);

    // The command palette sends people here with `?new` to start a project.
    onMount(() => {
        if (page.url.searchParams.has("new")) {
            open = "new";
            void goto("/projects", { replaceState: true });
        }
    });

    const groups = $derived([
        { key: "active", name: "Active", color: "var(--accent)", items: projectRows(projects.active) },
        { key: "archived", name: "Archived", color: "var(--text-muted)", items: projectRows(projects.archived) },
    ].filter((group) => group.items.length > 0));

    /** How many tasks each project has, counted from the tasks already loaded. */
    const taskCounts = $derived.by(() => {
        const counts = new Map<string, number>();

        for (const task of board.tasks) {
            if (task.projectId) {
                counts.set(task.projectId, (counts.get(task.projectId) ?? 0) + 1);
            }
        }

        return counts;
    });

    /** The right-click menu of a project: edit it, copy its name, or delete it. */
    function menuOf(project: Project): MenuItem[] {
        return [
            { type: "item", label: "Edit", icon: Pencil, onselect: () => void (open = project) },
            { type: "item", label: "Copy name", icon: Copy, onselect: async () => void (await copyText(project.name)) },
            { type: "separator" },
            {
                type: "item",
                label: "Delete",
                icon: Trash,
                danger: true,
                onselect: async () => {
                    if (await ask(`Delete "${project.name}"? Its tasks and transactions stay, without a project.`)) {
                        await projects.delete(project.id);
                    }
                },
            },
        ];
    }

    /** Writes the dates of a project, such as `14 Dec to 20 Jan`, or an empty text when it has none. */
    function datesOf(project: Project): string {
        const { startsOn, endsOn } = project;

        if (startsOn && endsOn) {
            return `${formatDayMonth(startsOn)} to ${formatDayMonth(endsOn)}`;
        }

        if (startsOn) {
            return `From ${formatDayMonth(startsOn)}`;
        }

        return endsOn ? `Until ${formatDayMonth(endsOn)}` : "";
    }

    /** Writes the number of tasks of a project, such as `3 tasks`. */
    function tasksText(project: Project): string {
        const count = taskCounts.get(project.id) ?? 0;

        return `${count} ${count === 1 ? "task" : "tasks"}`;
    }
</script>

<svelte:head>
    <title>Projects - Odyssey</title>
</svelte:head>

<PageHeader title="Projects">
    {#snippet phoneTools()}
        <Button round icon={Plus} label="Add project" kind="primary" onclick={() => (open = "new")} />
    {/snippet}
    {#snippet actions()}
        <Button onclick={() => (open = "new")}>
            <Plus size={16} aria-hidden="true" />
            Add project
        </Button>
    {/snippet}
</PageHeader>

{#if projects.state === "failed"}
    <LoadError message={projects.message} retry={() => projects.retry()} />
{:else if projects.state !== "ready"}
    <Skeleton />
{:else if projects.items.length === 0}
    <p class="muted">No projects yet. Add a project to group tasks, transactions and time.</p>
{/if}

{#each groups as group (group.key)}
    <section class="group" aria-labelledby="group-{group.key}">
        <h2 id="group-{group.key}">
            <span class="dot" style:background={group.color}></span>
            {group.name}
            <span class="count">{group.items.length}</span>
        </h2>

        <ul class="list">
            {#each group.items as { project, depth } (project.id)}
                <li animate:flip={{ duration: ms(quick) }} style:--depth={depth}>
                    <button class="row" type="button" use:rightClick={() => menuOf(project)} onclick={() => (open = project)}>
                        <span class="dot big" style:background={projectColor(project.colorIndex)} aria-hidden="true"></span>
                        <span class="name">{project.name}</span>
                        <span class="meta">{datesOf(project)}</span>
                        <span class="meta">{tasksText(project)}</span>
                        <span class="owner"><Avatar assignee={ownerOf(project, session.user)} size={24} /></span>
                    </button>
                </li>
            {/each}
        </ul>
    </section>
{/each}

{#if open}
    <ProjectDialog project={open === "new" ? undefined : open} onclose={() => (open = null)} />
{/if}

<style>
    .muted {
        max-width: 65ch;
        color: var(--text-muted);
    }

    .group {
        max-width: 56rem;
        margin-bottom: var(--space-6);
    }

    h2 {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin: 0 0 var(--space-2);
        font-size: var(--text-md);
    }

    .count {
        color: var(--text-muted);
        font-weight: 400;
    }

    .dot {
        flex: none;
        width: 8px;
        height: 8px;
        border-radius: 50%;
    }

    .dot.big {
        width: 0.75rem;
        height: 0.75rem;
    }

    .list {
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        list-style: none;
    }

    li + li {
        border-top: 1px solid var(--border);
    }

    .row {
        display: grid;
        grid-template-columns: auto minmax(0, 1fr) auto;
        align-items: center;
        gap: var(--space-3);
        width: 100%;
        padding: var(--space-3) var(--row-pad) var(--space-3) calc(var(--row-pad) + var(--depth, 0) * var(--space-6));
        border: 0;
        background: transparent;
        color: var(--text);
        text-align: left;
        cursor: pointer;
    }

    @media (hover: hover) {
        .row:hover {
            background: color-mix(in srgb, var(--text) 5%, transparent);
        }
    }

    .name {
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    /* On a phone the owner sits at the end of the first line and the dates go under the name. */
    .owner {
        display: inline-flex;
        grid-column: 3;
        grid-row: 1;
    }

    .meta {
        grid-column: 2;
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
    }

    @media (min-width: 48rem) {
        .row {
            grid-template-columns: auto minmax(0, 1fr) auto auto auto;
        }

        .owner,
        .meta {
            grid-column: auto;
            grid-row: auto;
        }
    }
</style>
