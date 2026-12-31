<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Plus from "@lucide/svelte/icons/plus";
    import Search from "@lucide/svelte/icons/search";
    import { page } from "$app/state";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { openCreateDialog } from "#lib/tasks/navigate.ts";
    import { taskViews } from "#lib/tasks/views.ts";
    import PhoneTasksBar from "./PhoneTasksBar.svelte";

    const options = $derived(taskViews.map((view) => ({ ...view, href: `${view.value}${page.url.search}` })));

</script>

<PhoneTasksBar />

<div class="wide-header">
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

        <Button data-fab onclick={openCreateDialog}>
            <Plus size={16} aria-hidden="true" />
            <span class="action-label">Add task</span>
        </Button>
    {/snippet}
</PageHeader>
</div>

<style>
    /* No box of its own, so the header inside still sticks to the page. */
    .wide-header {
        display: contents;
    }

    .search {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        width: 12.5rem;
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--field);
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
        font-size: var(--text-md);
    }

    .search input:focus-visible {
        outline: none;
    }

    /*
     * On a phone the views, search and add live in PhoneTasksBar, so only the title band shows here.
     * Phone-only, since the wide layout could not restore PageHeader's own display values.
     */
    @media (width < 48rem) {
        .wide-header :global(.views),
        .wide-header :global(.actions) {
            display: none;
        }
    }
</style>
