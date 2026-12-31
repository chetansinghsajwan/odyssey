<script lang="ts">
    import { flip } from "svelte/animate";
    import { arrive, collapse, ms, quick } from "@odyssey/mochi/motion.ts";
    import { formatDayHeading } from "@odyssey/mochi/dates.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { dayTotal, type DayGroup } from "#lib/finance/transactions.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import TransactionRow from "./TransactionRow.svelte";

    let {
        group,
        today,
        selectedId,
        onopen,
    }: {
        group: DayGroup;
        today: string;
        selectedId: string | null;
        onopen: (tx: Transaction, event: MouseEvent) => void;
    } = $props();

    const total = $derived(dayTotal(group));
</script>

<section class="day">
    <header>
        <h3>{formatDayHeading(group.date, today)}</h3>

        {#if total.kind === "net"}
            <span class="total">Net {formatMoney(total.minor, { sign: "always" })}</span>
        {:else if total.kind === "spent"}
            <span class="total">Spent {formatMoney(total.minor)}</span>
        {/if}
    </header>

    <div class="rows">
        {#each group.transactions as tx (tx.id)}
            <div class="item" in:arrive out:collapse animate:flip={{ duration: ms(quick) }}>
                <TransactionRow {tx} selected={tx.id === selectedId} {onopen} />
            </div>
        {/each}
    </div>
</section>

<style>
    /* Each day is a heading with its total, over a card of its transactions. */
    .day {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 0 var(--space-1);
    }

    h3 {
        margin: 0;
        font-size: var(--text-md);
    }

    .total {
        padding: 2px 10px;
        border-radius: 999px;
        background: var(--soft);
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 500;
        font-variant-numeric: tabular-nums;
    }

    .rows {
        overflow: hidden;
        border-radius: 18px;
        background: var(--surface);
    }

    .item + .item {
        border-top: 1px solid var(--border);
    }
</style>
