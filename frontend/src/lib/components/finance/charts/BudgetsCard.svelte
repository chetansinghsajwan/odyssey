<script lang="ts">
    import { budgetTable, type BudgetLine } from "#lib/finance/chart-tables.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import BudgetBar from "../BudgetBar.svelte";
    import ChartCard from "@odyssey/mochi/components/charts/ChartCard.svelte";

    let { lines, monthName }: { lines: BudgetLine[]; monthName: string } = $props();

    const budgeted = $derived(lines.reduce((sum, line) => sum + line.budgetMinor, 0));
    const spent = $derived(lines.reduce((sum, line) => sum + line.spentMinor, 0));
</script>

<ChartCard title="Budgets" sub={monthName} table={budgetTable(lines)}>
    {#snippet actions()}
        {#if lines.length > 0}
            <span class="total">
                {formatMoney(budgeted, { decimals: false })} budgeted,
                {formatMoney(spent, { decimals: false })} spent
            </span>
        {/if}
    {/snippet}

    {#if lines.length === 0}
        <p class="empty">
            No budgets set for this month. <a href="/finance/budgets">Set a budget</a> to compare it with your spending.
        </p>
    {/if}

    <div class="bud">
        {#each lines as line (line.categoryId)}
            <BudgetBar name={line.name} spentMinor={line.spentMinor} budgetMinor={line.budgetMinor} />
        {/each}
    </div>
</ChartCard>

<style>
    /* Two columns when both fit at 16rem, else one. The max() keeps it from ever making a third. */
    .bud {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(max(min(100%, 16rem), (100% - var(--space-6)) / 2), 1fr));
        gap: var(--space-3) var(--space-6);
    }

    .total,
    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
    }
</style>
