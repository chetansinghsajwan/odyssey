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

    {#each group.transactions as tx (tx.id)}
        <div class="item" in:arrive out:collapse animate:flip={{ duration: ms(quick) }}>
            <TransactionRow {tx} selected={tx.id === selectedId} {onopen} />
        </div>
    {/each}
</section>

<style>
    /* Each day is a stop: a ring on the line, with its transactions hanging off it. */
    /*
     * The line runs on through the list's gap to the next day: the padding draws it over the gap,
     * and the negative margin gives the gap back.
     */
    .day {
        margin-left: var(--space-2);
        margin-bottom: calc(-1 * var(--space-3));
        padding-bottom: var(--space-3);
        padding-left: var(--space-4);
        border-left: 1.5px solid var(--border);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        position: relative;
        padding: var(--space-2) var(--space-3) var(--space-2) 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    header::before {
        position: absolute;
        top: 50%;
        /* Centered on the day's border: back over the padding, then half the border and half the ring. */
        left: calc(-1 * var(--space-4) - 0.75px - 5.5px);
        width: 11px;
        height: 11px;
        margin-top: -5.5px;
        box-sizing: border-box;
        border: 2px solid var(--text);
        border-radius: 50%;
        background: var(--bg);
        content: "";
    }

    /* Rows are divided by lines only on a wide screen. */
    @media (min-width: 48rem) {
        .item {
            border-bottom: 1px solid var(--border);
        }

        .item:last-child {
            border-bottom: 0;
        }
    }

    h3 {
        margin: 0;
        color: var(--text);
        font-family: var(--font-display);
        font-size: var(--text-md);
    }

    .total {
        font-variant-numeric: tabular-nums;
    }
</style>
