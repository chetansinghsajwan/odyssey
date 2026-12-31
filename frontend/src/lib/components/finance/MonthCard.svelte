<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { addMonths, formatMonth, type IsoMonth } from "@odyssey/mochi/dates.ts";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";
    import type { Transaction } from "#lib/finance/types.ts";

    let {
        month,
        transactions,
        onchange,
    }: { month: IsoMonth; transactions: Transaction[]; onchange: (month: IsoMonth) => void } = $props();

    const sums = $derived(sumTransactions(transactions, displayCurrency.code));
</script>

<!-- The month being looked at, with a way to step to the next or previous one, and what it adds up to. -->
<section class="month" aria-label={formatMonth(month)}>
    <div class="nav">
        <Button round icon={ChevronLeft} label="Previous month" onclick={() => onchange(addMonths(month, -1))} />
        <h2 aria-live="polite">{formatMonth(month)}</h2>
        <Button round icon={ChevronRight} label="Next month" onclick={() => onchange(addMonths(month, 1))} />
    </div>

    <span class="label">Net this month</span>
    <span class="net" class:negative={sums.netMinor < 0}>{formatMoney(sums.netMinor, { sign: "always" })}</span>

    <div class="pills">
        <span class="pill income">Income {formatMoney(sums.incomeMinor)}</span>
        <span class="pill">Spent {formatMoney(sums.expenseMinor)}</span>
    </div>
</section>

<style>
    .month {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-4) var(--space-4) var(--space-6);
        border-radius: var(--radius-dialog);
        background: var(--surface);
        box-shadow: var(--shadow-card);
    }

    .nav {
        display: flex;
        align-items: center;
        justify-content: space-between;
        align-self: stretch;
    }

    .nav :global(.icon-button.round) {
        width: 2.75rem;
        height: 2.75rem;
        border: 0;
        background: var(--soft);
    }

    h2 {
        margin: 0;
        font-size: var(--text-md);
    }

    .label {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .net {
        font-size: var(--text-2xl);
        font-weight: 300;
        line-height: 1;
        letter-spacing: -0.02em;
        font-variant-numeric: tabular-nums;
    }

    .net.negative {
        color: var(--danger);
    }

    .pills {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        gap: var(--space-2);
        margin-top: var(--space-2);
    }

    .pill {
        display: inline-flex;
        align-items: center;
        height: 2rem;
        padding: 0 var(--space-3);
        border-radius: 999px;
        background: var(--soft);
        font-size: var(--text-sm);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .pill.income {
        background: color-mix(in srgb, var(--success) 14%, var(--surface));
        color: var(--success);
    }
</style>
