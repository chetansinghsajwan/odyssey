<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { flip } from "svelte/animate";
    import { page } from "$app/state";
    import MonthNav from "#lib/components/finance/MonthNav.svelte";
    import BulkTransactionBar from "#lib/components/finance/BulkTransactionBar.svelte";
    import DayGroup from "#lib/components/finance/DayGroup.svelte";
    import SideColumn from "#lib/components/finance/SideColumn.svelte";
    import TransactionFilters from "#lib/components/finance/TransactionFilters.svelte";
    import TransactionPanel from "#lib/components/finance/TransactionPanel.svelte";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { todayDate } from "@odyssey/mochi/dates.ts";
    import { groupByDay, hasFilters } from "#lib/finance/transactions.ts";
    import { showTransaction } from "#lib/finance/navigate.ts";
    import { parseTxQuery, type TxOpenState } from "#lib/finance/tx-query.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { ms, quick } from "@odyssey/mochi/motion.ts";
    import { transactionSelection } from "#lib/selection/current.ts";
    import { onDestroy } from "svelte";

    const today = todayDate();

    const open = $derived(parseTxQuery(page.url.searchParams));
    const selectedId = $derived(open.mode === "view" || open.mode === "edit" ? open.id : null);
    const groups = $derived(groupByDay(finance.visibleTransactions, displayCurrency.code));

    /** Moves to another open state by changing the page address. */
    function show(state: TxOpenState, replace = false) {
        void showTransaction(state, replace);
    }

    /** The ids of the transactions on screen, in order, which a shift-click range runs through. */
    const order = $derived(groups.flatMap((group) => group.transactions.map((tx) => tx.id)));

    // A transaction that is filtered out or removed is not picked any more.
    $effect(() => transactionSelection.keep(order));

    onDestroy(() => transactionSelection.clear());

    /** A click picks the transaction when the selection takes it, and opens it otherwise. */
    function clickTransaction(tx: Transaction, event: MouseEvent) {
        if (!transactionSelection.click(event, tx.id, order)) {
            openTransaction(tx);
        }
    }

    /** Opens a transaction in the side panel. */
    function openTransaction(tx: Transaction) {
        show({ mode: "view", id: tx.id });
    }
</script>

<div class="work">
    <section class="list" aria-label="Transactions">
        <div class="controls">
            <MonthNav month={finance.month} onchange={(month) => finance.setMonth(month)} />
            <TransactionFilters />
        </div>

        {#if finance.monthState === "failed"}
            <LoadError message={finance.monthMessage} retry={() => finance.loadMonth()} />
        {:else if finance.monthState !== "ready"}
            <Skeleton rows={6} />
        {:else if groups.length === 0}
            <p class="empty">
                {hasFilters(finance.filters)
                    ? "No transaction matches these filters. Clear a filter to see more."
                    : "No transactions this month. Choose Add transaction or press N to add one."}
            </p>
        {/if}

        {#each groups as group (group.date)}
            <div animate:flip={{ duration: ms(quick) }}>
                <DayGroup {group} {today} {selectedId} onopen={clickTransaction} />
            </div>
        {/each}
    </section>

    {#if transactionSelection.size > 0}
        <BulkTransactionBar />
    {/if}

    {#if selectedId}
        <TransactionPanel
            id={selectedId}
            onedit={() => show({ mode: "edit", id: selectedId })}
            onclose={() => show({ mode: "none" }, true)}
        />
    {:else}
        <SideColumn {today} />
    {/if}
</div>

<style>
    .work {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
    }

    /* Side by side only from 64rem: below it the list would be crushed beside the side column. */
    @media (min-width: 64rem) {
        .work {
            flex-direction: row;
            align-items: flex-start;
        }
    }

    .list {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
    }

    .controls {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-3) var(--space-4);
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
    }

    .empty {
        padding: var(--space-8) 0;
        text-align: center;
    }
</style>
