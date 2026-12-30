<script lang="ts">
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";

    let { transactions }: { transactions: Transaction[] } = $props();

    const sums = $derived(sumTransactions(transactions, displayCurrency.code));
</script>

<dl class="summary">
    <div>
        <dt>Income</dt>
        <dd class="income">{formatMoney(sums.incomeMinor)}</dd>
    </div>
    <div>
        <dt>Expenses</dt>
        <dd>{formatMoney(sums.expenseMinor)}</dd>
    </div>
    <div class="net">
        <dt>Net</dt>
        <dd class:negative={sums.netMinor < 0}>{formatMoney(sums.netMinor, { sign: "always" })}</dd>
    </div>
</dl>

<style>
    .summary {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        margin: 0;
        font-size: var(--text-sm);
    }

    .summary div {
        display: flex;
        justify-content: space-between;
        gap: var(--space-2);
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
        color: var(--success);
    }

    .net {
        padding-top: var(--space-1);
        border-top: 1px solid var(--border);
    }

    .negative {
        color: var(--danger);
    }
</style>
