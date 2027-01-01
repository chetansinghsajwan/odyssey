<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import ListFilter from "@lucide/svelte/icons/list-filter";
    import Plus from "@lucide/svelte/icons/plus";
    import Settings from "@lucide/svelte/icons/settings";
    import Search from "@lucide/svelte/icons/search";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import PageHeader from "@odyssey/mochi/components/PageHeader.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import { todayDate } from "@odyssey/mochi/dates.ts";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";
    import { showTransaction } from "#lib/finance/navigate.ts";

    /** The tabs of the finance area. */
    const tabs = [
        { value: "/finance/transactions", label: "Transactions", href: "/finance/transactions" },
        { value: "/finance/charts", label: "Charts", href: "/finance/charts" },
        { value: "/finance/budgets", label: "Budgets", href: "/finance/budgets" },
    ];

    const path = $derived(page.url.pathname.replace(/\/$/, "") || "/");
    const isTransactions = $derived(path === "/finance/transactions");

    /** What was spent today, from the loaded month, which holds today only when it is this month. */
    const spentToday = $derived.by(() => {
        const today = todayDate();
        const todays = finance.monthTransactions.filter((tx) => tx.occurredOn === today);

        return todays.length === 0 ? undefined : `Spent ${formatMoney(sumTransactions(todays, displayCurrency.code).expenseMinor)} today`;
    });

    /** Shows or hides the filter chips under the month card. */
    function toggleFilters() {
        finance.areFiltersOpen = !finance.areFiltersOpen;
    }

    /** Opens the dialog for a new transaction. */
    function addTransaction() {
        void showTransaction({ mode: "new" });
    }
</script>

<PageHeader title="Money" detail={spentToday} phoneViews>
    {#snippet views()}
        <span class="tabs"><Segmented options={tabs} value={path} label="Money" tone="raised" /></span>
    {/snippet}

    {#snippet phoneTools()}
        {#if isTransactions}
            <Button round icon={ListFilter} label="Search and filters" aria-expanded={finance.areFiltersOpen} onclick={toggleFilters} />
        {/if}
        <Button round icon={Settings} label="Manage" onclick={() => goto("/finance/manage")} />
        <Button round icon={Plus} label="Add transaction" kind="primary" onclick={addTransaction} />
    {/snippet}

    {#snippet actions()}
        <span class="tools">
        {#if isTransactions}
            <label class="search">
                <Search size={16} aria-hidden="true" />
                <input
                    type="search"
                    placeholder="Search transactions"
                    aria-label="Search transactions"
                    value={finance.filters.search}
                    oninput={(event) => finance.setFilters({ ...finance.filters, search: event.currentTarget.value })}
                />
            </label>
            <Button round icon={ListFilter} label="Filters" aria-expanded={finance.areFiltersOpen} onclick={toggleFilters} />
        {/if}
        <Button round icon={Settings} label="Manage" onclick={() => goto("/finance/manage")} />
        <Button class="add" onclick={addTransaction}>
            <Plus size={16} aria-hidden="true" />
            Add transaction
        </Button>
        </span>
    {/snippet}
</PageHeader>

<style>
    .search {
        display: inline-flex;
        align-items: center;
        gap: var(--space-2);
        flex: 0 1 15rem;
        min-width: 9rem;
        height: 2.75rem;
        padding: 0 var(--space-4);
        border-radius: 999px;
        background: var(--surface);
        box-shadow: 0 1px 3px rgb(12 43 53 / 8%);
        color: var(--text-muted);
    }

    .search:focus-within {
        outline: 2px solid var(--accent);
    }

    /* No width of its own, so the field can shrink to its min-width before the row wraps. */
    .search input {
        flex: 1;
        width: 0;
        min-width: 0;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .tools {
        display: contents;
    }

    .tabs {
        display: contents;
    }

    /* On a wide screen each tab is as wide as the longest, once the row has room for it. */
    @media (min-width: 85rem) {
        .tabs :global(.seg a) {
            flex: 0 0 7.5rem;
        }
    }

    /* The header's round buttons are a size smaller than the phone's top bar. */
    .tools :global(.icon-button.round) {
        width: 2.75rem;
        height: 2.75rem;
    }

    .tools :global(.add) {
        flex: none;
        height: 2.75rem;
        white-space: nowrap;
        padding: 0 var(--space-4);
        border-radius: 999px;
    }
</style>
