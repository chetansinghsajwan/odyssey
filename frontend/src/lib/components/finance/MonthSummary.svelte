<script lang="ts">
    import { formatInr } from "#lib/finance/money.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";

    let { transactions }: { transactions: Transaction[] } = $props();

    const sums = $derived(sumTransactions(transactions));
</script>

<dl class="summary">
    <div>
        <dt>Income</dt>
        <dd class="income">{formatInr(sums.incomeMinor)}</dd>
    </div>
    <div>
        <dt>Expenses</dt>
        <dd>{formatInr(sums.expenseMinor)}</dd>
    </div>
    <div class="net">
        <dt>Net</dt>
        <dd class:negative={sums.netMinor < 0}>{formatInr(sums.netMinor, { sign: "always" })}</dd>
    </div>
</dl>

<style>
    .summary {
        display: flex;
        flex-direction: column;
        gap: 0.375rem;
        margin: 0;
        font-size: var(--text-sm);
    }

    .summary div {
        display: flex;
        justify-content: space-between;
        gap: 0.5rem;
    }

    dt {
        color: var(--text-muted);
    }

    dd {
        margin: 0;
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .income {
        color: var(--green);
    }

    .net {
        padding-top: 0.375rem;
        border-top: 1px solid var(--border);
    }

    .negative {
        color: var(--red);
    }
</style>
