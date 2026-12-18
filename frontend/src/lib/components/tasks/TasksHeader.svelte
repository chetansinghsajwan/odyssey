<script lang="ts">
    import ChartGantt from "@lucide/svelte/icons/chart-gantt";
    import List from "@lucide/svelte/icons/list";
    import Plus from "@lucide/svelte/icons/plus";
    import Search from "@lucide/svelte/icons/search";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import Tag from "@lucide/svelte/icons/tag";
    import { page } from "$app/state";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Segmented from "#lib/components/Segmented.svelte";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openCreateDialog } from "#lib/tasks/navigate.ts";

    /** The views of the tasks and the page that manages their tags. They share the panel, so a switch keeps the open task. */
    const views = [
        { value: "/", label: "Board", icon: SquareKanban },
        { value: "/list", label: "List", icon: List },
        { value: "/gantt", label: "Gantt", icon: ChartGantt },
        { value: "/tags", label: "Tags", icon: Tag },
    ];

    const options = $derived(views.map((view) => ({ ...view, href: `${view.value}${page.url.search}` })));

</script>

<PageHeader title="Tasks">
    {#snippet views()}
        <Segmented {options} value={page.url.pathname} label="Task views" />
    {/snippet}

    {#snippet actions()}
            <label class="search">
                <Search size={16} aria-hidden="true" />
                <input
                    id="task-search"
                    type="search"
                    placeholder="Search tasks"
                    aria-label="Search tasks"
                    bind:value={listState.filter.search}
                />
            </label>

        <button class="button" type="button" onclick={openCreateDialog}>
            <Plus size={16} aria-hidden="true" />
            Add task
        </button>
    {/snippet}
</PageHeader>

<style>
    .search {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        width: 12.5rem;
        padding: 0.4375rem 0.75rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text-muted);
    }

    .search:focus-within {
        border-color: var(--accent);
    }

    .search input {
        flex: 1;
        min-width: 0;
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .search input:focus-visible {
        outline: none;
    }

    @media (pointer: coarse) {
        .search input {
            font-size: var(--text-base);
        }
    }

    @media (max-width: 48rem) {
        .search {
            flex: 1;
            width: auto;
        }
    }
</style>
