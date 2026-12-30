<script lang="ts">
    import ChartPie from "@lucide/svelte/icons/chart-pie";
    import ListFilter from "@lucide/svelte/icons/list-filter";
    import PiggyBank from "@lucide/svelte/icons/piggy-bank";
    import Plus from "@lucide/svelte/icons/plus";
    import Receipt from "@lucide/svelte/icons/receipt";
    import Settings from "@lucide/svelte/icons/settings";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Segmented from "#lib/components/Segmented.svelte";
    import ViewMenu from "#lib/components/ViewMenu.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { showTransaction } from "#lib/finance/navigate.ts";

    /** The tabs of the finance area. */
    const tabs = [
        { value: "/finance/transactions", label: "Transactions", href: "/finance/transactions", icon: Receipt },
        { value: "/finance/charts", label: "Charts", href: "/finance/charts", icon: ChartPie },
        { value: "/finance/budgets", label: "Budgets", href: "/finance/budgets", icon: PiggyBank },
    ];

    const path = $derived(page.url.pathname.replace(/\/$/, "") || "/");
    const isManage = $derived(path === "/finance/manage");

    /** Opens the dialog for a new transaction. */
    function addTransaction() {
        void showTransaction({ mode: "new" });
    }
</script>

<PageHeader title="Finance">
    {#snippet views()}
        <Segmented options={tabs} value={path} label="Finance" />
    {/snippet}

    {#snippet phoneTools()}
        {#if path === "/finance/transactions"}
            <button
                class="round"
                class:on={finance.areFiltersOpen}
                type="button"
                aria-label="Search and filters"
                aria-expanded={finance.areFiltersOpen}
                onclick={() => (finance.areFiltersOpen = !finance.areFiltersOpen)}
            >
                <ListFilter size={20} aria-hidden="true" />
            </button>
        {/if}
        <ViewMenu options={tabs} value={path} onselect={(tab) => goto(tab)} />
    {/snippet}

    {#snippet actions()}
        <a class="manage" href="/finance/manage" aria-current={isManage ? "page" : undefined}>
            <Settings size={16} aria-hidden="true" />
            <span class="action-label">Manage</span>
        </a>

        <button type="button" onclick={addTransaction}>
            <Plus size={16} aria-hidden="true" />
            <span class="action-label">Add transaction</span>
            <kbd title="Press N to add a transaction">N</kbd>
        </button>
    {/snippet}
</PageHeader>

<style>
    .manage {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border-radius: var(--radius);
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .manage[aria-current="page"] {
        color: var(--accent);
    }

    @media (hover: hover) {
        .manage:hover {
            color: var(--accent);
        }
    }

    kbd {
        padding: 0 var(--space-1);
        border: 1px solid color-mix(in srgb, var(--accent-text) 40%, transparent);
        border-radius: 5px;
        font: inherit;
        font-size: var(--text-2xs);
        font-weight: 500;
        opacity: 0.8;
    }

    @media (max-width: 48rem) {
        kbd {
            display: none;
        }
    }
</style>
