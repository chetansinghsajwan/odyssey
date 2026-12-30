<script lang="ts">
    import { formatMonth, monthOf } from "#lib/finance/dates.ts";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { lookOf } from "#lib/finance/category-color.ts";
    import type { BudgetLine } from "#lib/finance/chart-tables.ts";
    import type { ReportRange } from "#lib/finance/range.ts";
    import {
        categoryTotals,
        compareNote,
        dailyExpenses,
        kpiTiles,
        totalsOf,
    } from "#lib/finance/report.ts";
    import type { ReportBucket } from "#lib/finance/types.ts";
    import BudgetsCard from "./BudgetsCard.svelte";
    import CategorySpendingCard from "./CategorySpendingCard.svelte";
    import DailySpendingCard from "./DailySpendingCard.svelte";
    import KpiTile from "./KpiTile.svelte";

    let {
        buckets,
        previousBuckets,
        previousLabel,
        range,
        today,
        showBudgets,
        leftOutId,
        onleaveout,
    }: {
        buckets: ReportBucket[];
        previousBuckets: ReportBucket[] | null;
        previousLabel: string | null;
        range: ReportRange;
        today: string;
        showBudgets: boolean;
        leftOutId: string;
        onleaveout: (categoryId: string) => void;
    } = $props();

    const totals = $derived(totalsOf(buckets));
    const categories = $derived(categoryTotals(buckets));

    const previous = $derived(
        previousBuckets && previousLabel
            ? { totals: totalsOf(previousBuckets), label: previousLabel }
            : null,
    );

    const tiles = $derived(
        kpiTiles(
            totals,
            compareNote(
                totals.incomeMinor,
                previous && { minor: previous.totals.incomeMinor, label: previous.label },
            ),
            compareNote(
                totals.expenseMinor,
                previous && { minor: previous.totals.expenseMinor, label: previous.label },
            ),
            range.isRunning,
        ),
    );

    const daily = $derived(dailyExpenses(buckets, leftOutId || null));

    /** The categories with spending in the period, for the "leave out" choice. */
    const leftOutOptions = $derived(
        categories
            .filter((total) => total.categoryId !== null)
            .map((total) => ({
                value: total.categoryId ?? "",
                label: lookOf(total.categoryId, finance.categoriesById).name,
            })),
    );

    /**
     * Every budget in the workspace's currency with what the month has spent so far. The report
     * counts that currency only, so a budget in another one has nothing to compare with here.
     */
    const budgetLines = $derived<BudgetLine[]>(
        finance.budgets
            .filter((budget) => budget.currencyCode === displayCurrency.code)
            .map((budget) => ({
            categoryId: budget.categoryId,
            name: finance.categoriesById.get(budget.categoryId)?.name ?? "Deleted category",
            budgetMinor: budget.amountMinor,
            spentMinor:
                categories.find((total) => total.categoryId === budget.categoryId)?.expenseMinor ??
                0,
        })),
    );
</script>

<div class="kpis">
    {#each tiles as kpi (kpi.label)}
        <KpiTile {kpi} />
    {/each}
</div>

<div class="grid2">
    <CategorySpendingCard totals={categories} periodTitle={range.title} />
    <DailySpendingCard
        points={daily}
        {today}
        {leftOutId}
        {leftOutOptions}
        {onleaveout}
    />
</div>

{#if showBudgets}
    <BudgetsCard lines={budgetLines} monthName={formatMonth(monthOf(range.from))} />
{/if}

<style>
    .kpis {
        display: grid;
        grid-template-columns: repeat(4, minmax(0, 1fr));
        gap: var(--space-3);
    }

    .grid2 {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: var(--space-3);
    }

    @media (max-width: 64rem) {
        .kpis {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }

        .grid2 {
            grid-template-columns: minmax(0, 1fr);
        }
    }

    @media (max-width: 30rem) {
        .kpis {
            grid-template-columns: minmax(0, 1fr);
        }
    }
</style>
