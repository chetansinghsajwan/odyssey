<script lang="ts">
    import { formatDayHeading } from "#lib/finance/dates.ts";
    import { formatInr } from "#lib/finance/money.ts";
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
        onopen: (tx: Transaction) => void;
    } = $props();

    const total = $derived(dayTotal(group));
</script>

<section class="day">
    <header>
        <h3>{formatDayHeading(group.date, today)}</h3>

        {#if total.kind === "net"}
            <span class="total">Net {formatInr(total.minor, { sign: "always" })}</span>
        {:else if total.kind === "spent"}
            <span class="total">Spent {formatInr(total.minor)}</span>
        {/if}
    </header>

    {#each group.transactions as tx (tx.id)}
        <TransactionRow {tx} selected={tx.id === selectedId} {onopen} />
    {/each}
</section>

<style>
    .day {
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 0.4rem 0.875rem;
        border-bottom: 1px solid var(--border);
        background: color-mix(in srgb, var(--text) 4%, transparent);
        color: var(--text-muted);
        font-size: 0.75rem;
    }

    h3 {
        margin: 0;
        color: var(--text);
        font-size: 0.8125rem;
    }

    .total {
        font-variant-numeric: tabular-nums;
    }
</style>
