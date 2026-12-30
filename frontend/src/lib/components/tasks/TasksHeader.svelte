<script lang="ts">
    import ChartGantt from "@lucide/svelte/icons/chart-gantt";
    import List from "@lucide/svelte/icons/list";
    import Plus from "@lucide/svelte/icons/plus";
    import Rows2 from "@lucide/svelte/icons/rows-2";
    import Search from "@lucide/svelte/icons/search";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import { page } from "$app/state";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Segmented from "#lib/components/Segmented.svelte";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openCreateDialog } from "#lib/tasks/navigate.ts";

    /** The views of the tasks. They share the panel, so a switch keeps the open task. */
    const views = [
        { value: "/tasks/board", label: "Board", icon: SquareKanban },
        { value: "/tasks/list", label: "List", icon: List },
        { value: "/tasks/gantt", label: "Gantt", icon: ChartGantt },
        { value: "/tasks/cards", label: "Cards", icon: Rows2 },
    ];

    const options = $derived(views.map((view) => ({ ...view, href: `${view.value}${page.url.search}` })));

</script>

<PageHeader title="Tasks">
    {#snippet views()}
        <div class="view-segmented">
            <Segmented {options} value={page.url.pathname} label="Task views" />
        </div>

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

        <button type="button" data-fab onclick={openCreateDialog}>
            <Plus size={16} aria-hidden="true" />
            <span class="fab-label">Add task</span>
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
        background: var(--bg);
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
        /* The phone's switch is a dropdown beside the filters, so the header's row has nothing in it. */
        :global(.views:has(> .view-segmented)) {
            display: none;
        }

        /* The add button floats over the page and the tab bar fade, bottom right, as a round icon. */
        button[data-fab] {
            position: fixed;
            right: 1rem;
            bottom: calc(5.25rem + env(safe-area-inset-bottom));
            z-index: 11;
            justify-content: center;
            width: 3.5rem;
            height: 3.5rem;
            padding: 0;
            border-radius: 50%;
        }

        button[data-fab] > :global(svg) {
            width: 1.5rem;
            height: 1.5rem;
        }

        /* The name stays for screen readers. */
        .fab-label {
            position: absolute;
            width: 1px;
            height: 1px;
            overflow: hidden;
            clip-path: inset(50%);
            white-space: nowrap;
        }

        .search {
            flex: 1;
            width: auto;
        }
    }
</style>
