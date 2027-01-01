<script lang="ts">
    import { formatMonth, monthOf } from "@odyssey/mochi/dates.ts";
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
    import KpiTile from "@odyssey/mochi/components/charts/KpiTile.svelte";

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

<div class="kpi-slot">
    <div class="kpis">
        {#each tiles as kpi (kpi.label)}
            <KpiTile {kpi} />
        {/each}
    </div>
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
    /* The tiles go one, two or four to a row by the room they have, never three and one. */
    .kpi-slot {
        container-type: inline-size;
    }

    .kpis {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        gap: var(--space-3);
    }

    @container (min-width: 26rem) {
        .kpis {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }
    }

    @container (min-width: 46rem) {
        .kpis {
            grid-template-columns: repeat(4, minmax(0, 1fr));
        }
    }

    /* Two columns when both fit at 22rem, else one. The max() keeps it from ever making a third. */
    .grid2 {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(max(min(100%, 22rem), (100% - var(--space-3)) / 2), 1fr));
        gap: var(--space-3);
    }
</style>
