<script lang="ts">
    import ListFilter from "@lucide/svelte/icons/list-filter";
    import Menu from "@lucide/svelte/icons/menu";
    import Plus from "@lucide/svelte/icons/plus";
    import Search from "@lucide/svelte/icons/search";
    import X from "@lucide/svelte/icons/x";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { sidebar } from "#lib/layout/current.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openCreateDialog } from "#lib/tasks/navigate.ts";
    import { taskViews } from "#lib/tasks/views.ts";
    import ViewMenu from "@odyssey/mochi/components/ViewMenu.svelte";

    /** True while the search field replaces the buttons. A search with text keeps it open. */
    let isSearching = $state(listState.filter.search !== "");

    /** Puts the cursor in the search field as it appears. */
    function focus(node: HTMLInputElement) {
        node.focus();
    }

    function closeSearch() {
        isSearching = false;
        listState.filter.search = "";
    }
</script>

<!-- The phone's tasks header: the menu, then search, filters, view and add as round buttons. -->
<header class="mobile-bar tasks-phone-bar">
    <button class="round" type="button" aria-label="Open the menu" onclick={() => sidebar.setDrawer(true)}>
        <Menu size={20} aria-hidden="true" />
    </button>

    {#if isSearching}
        <label class="search">
            <Search size={18} aria-hidden="true" />
            <input type="search" placeholder="Search tasks" aria-label="Search tasks" bind:value={listState.filter.search} use:focus />
            <button class="close" type="button" aria-label="Close search" onclick={closeSearch}>
                <X size={18} aria-hidden="true" />
            </button>
        </label>
    {:else}
        <div class="buttons">
            <button class="round" type="button" aria-label="Search tasks" onclick={() => (isSearching = true)}>
                <Search size={18} aria-hidden="true" />
            </button>
            <button
                class="round"
                class:on={listState.areFiltersOpen}
                type="button"
                aria-label="Filters"
                aria-expanded={listState.areFiltersOpen}
                onclick={() => (listState.areFiltersOpen = !listState.areFiltersOpen)}
            >
                <ListFilter size={20} aria-hidden="true" />
            </button>
            <ViewMenu options={taskViews} value={page.url.pathname} onselect={(view) => goto(`${view}${page.url.search}`)} />
            <button class="round add" type="button" aria-label="New task" onclick={openCreateDialog}>
                <Plus size={22} aria-hidden="true" />
            </button>
        </div>
    {/if}
</header>

<style>
    /* The app's top bar styles this one, and hides it on wide screens. On the tasks pages it takes the place of the app's own. */
    :global(.shell:has(.tasks-phone-bar) .mobile-bar:not(.tasks-phone-bar)) {
        display: none;
    }

    .tasks-phone-bar {
        justify-content: space-between;
    }

    .buttons {
        display: flex;
        gap: var(--space-2);
    }

    .tasks-phone-bar :global(.round.on),
    .tasks-phone-bar :global(.round[data-state="open"]) {
        border-color: var(--accent);
        color: var(--accent);
    }

    .tasks-phone-bar .add {
        border: 0;
        background: var(--accent);
        color: var(--accent-text);
    }

    .search {
        display: flex;
        flex: 1;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
        height: 3.25rem;
        padding: 0 var(--space-1) 0 var(--space-4);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: color-mix(in srgb, var(--surface) 35%, transparent);
        -webkit-backdrop-filter: blur(6px) saturate(1.2);
        backdrop-filter: blur(6px) saturate(1.2);
        color: var(--text-muted);
    }

    .search input {
        flex: 1;
        min-width: 0;
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
    }

    .search input:focus-visible {
        outline: none;
    }

    .close {
        display: flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 2.75rem;
        height: 2.75rem;
        padding: 0;
        border: 0;
        border-radius: 50%;
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
    }
</style>
