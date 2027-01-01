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
    import Button from "@odyssey/mochi/components/Button.svelte";
    import ViewMenu from "@odyssey/mochi/components/ViewMenu.svelte";
    import { expandFrom } from "@odyssey/mochi/motion.ts";

    /** True while the search field replaces the buttons. A search with text keeps it open. */
    let isSearching = $state(listState.filter.search !== "");

    /** The search button's place, which the field grows out of and shrinks back into. */
    let searchSlot = $state<HTMLElement>();

    /** Puts the cursor in the search field as it appears. */
    function focus(node: HTMLInputElement) {
        node.focus();
    }

    function closeSearch() {
        isSearching = false;
        listState.filter.search = "";
    }
</script>

<!-- The phone's tasks header: the menu, then search, filters, view and add as icon buttons. -->
<header class="mobile-bar tasks-phone-bar">
    <Button round icon={Menu} label="Open the menu" onclick={() => sidebar.setDrawer(true)} />

    <!-- The buttons keep their place under the open field, so it can grow out of the search button. -->
    <div class="tools">
        <div class="buttons" class:hidden={isSearching} inert={isSearching}>
            <span class="slot" bind:this={searchSlot}>
                <Button round icon={Search} label="Search tasks" onclick={() => (isSearching = true)} />
            </span>
            <Button
                round
                icon={ListFilter}
                label="Filters"
                aria-expanded={listState.areFiltersOpen}
                onclick={() => (listState.areFiltersOpen = !listState.areFiltersOpen)}
            />
            <ViewMenu round options={taskViews} value={page.url.pathname} onselect={(view) => goto(`${view}${page.url.search}`)} />
            <Button round icon={Plus} label="New task" kind="primary" onclick={openCreateDialog} />
        </div>

        {#if isSearching}
            <label
                class="search"
                in:expandFrom={{ from: () => searchSlot }}
                out:expandFrom={{ from: () => searchSlot, opening: false }}
            >
                <Search class="search-icon" size={18} aria-hidden="true" />
                <input type="search" placeholder="Search tasks" aria-label="Search tasks" bind:value={listState.filter.search} use:focus />
                <button class="close" type="button" aria-label="Close search" onclick={closeSearch}>
                    <X size={18} aria-hidden="true" />
                </button>
            </label>
        {/if}
    </div>
</header>

<style>
    /* The app's top bar styles this one, and hides it on wide screens. On the tasks pages it takes the place of the app's own. */
    :global(.shell:has(.page:not(.leaving) .tasks-phone-bar) .mobile-bar:not(.tasks-phone-bar)) {
        display: none;
    }

    .tasks-phone-bar {
        justify-content: space-between;
    }

    .tools {
        position: relative;
        display: flex;
        flex: 1;
        justify-content: flex-end;
        min-width: 0;
    }

    .buttons {
        display: flex;
        gap: var(--space-2);
        transition: opacity var(--motion);
    }

    .buttons.hidden {
        opacity: 0;
    }

    .slot {
        display: flex;
    }

    .search {
        position: absolute;
        inset: 0;
        display: flex;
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

    .search :global(.search-icon) {
        flex: none;
        translate: var(--shift, 0) 0;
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
