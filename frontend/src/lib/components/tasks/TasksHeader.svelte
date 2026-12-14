<script lang="ts">
    import ChartGantt from "@lucide/svelte/icons/chart-gantt";
    import List from "@lucide/svelte/icons/list";
    import Plus from "@lucide/svelte/icons/plus";
    import Search from "@lucide/svelte/icons/search";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import { page } from "$app/state";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openCreateDialog } from "#lib/tasks/navigate.ts";

    /** The three views of the tasks. They share the panel, so a switch keeps the open task. */
    const views = [
        { href: "/", label: "Board", icon: SquareKanban },
        { href: "/list", label: "List", icon: List },
        { href: "/gantt", label: "Gantt", icon: ChartGantt },
    ];

    const showsSearch = $derived(page.url.pathname === "/list");
</script>

<div class="bar">
    <h1>Tasks</h1>

    <nav class="tabs" aria-label="Task views">
        {#each views as view (view.href)}
            <a
                class="tab"
                href="{view.href}{page.url.search}"
                aria-current={page.url.pathname === view.href ? "page" : undefined}
            >
                <view.icon size={14} aria-hidden="true" />
                {view.label}
            </a>
        {/each}
    </nav>

    <span class="grow"></span>

    {#if showsSearch}
        <label class="search">
            <Search size={16} aria-hidden="true" />
            <input
                type="search"
                placeholder="Search tasks"
                aria-label="Search tasks"
                bind:value={listState.filter.search}
            />
        </label>
    {/if}

    <button class="button add" type="button" onclick={openCreateDialog}>
        <Plus size={16} aria-hidden="true" />
        Add task
    </button>
</div>

<style>
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 0.75rem;
    }

    h1 {
        margin: 0;
        font-size: var(--text-lg);
    }

    .tabs {
        display: flex;
        gap: 2px;
        margin-left: 0.75rem;
        padding: 2px;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
    }

    .tab {
        display: flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.625rem;
        border-radius: 6px;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .tab:hover {
        color: var(--text);
    }

    .tab[aria-current="page"] {
        background: var(--accent);
        color: var(--accent-text);
        font-weight: 600;
    }

    .grow {
        flex: 1;
    }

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

    .add {
        font-size: var(--text-sm);
    }

    @media (pointer: coarse) {
        .tab {
            min-height: 2.25rem;
        }

        .search input {
            font-size: var(--text-base);
        }
    }

    @media (max-width: 48rem) {
        .tabs {
            margin-left: 0;
        }

        .search {
            order: 5;
            width: 100%;
        }
    }
</style>
