<script lang="ts">
    import { budgetProgress } from "#lib/finance/budgets.ts";
    import { finance } from "#lib/finance/current.ts";
    import { formatMonth } from "@odyssey/mochi/dates.ts";
    import { spentByCategory } from "#lib/finance/transactions.ts";
    import BudgetBar from "./BudgetBar.svelte";
    import MonthSummary from "./MonthSummary.svelte";
    import UpcomingRecurring from "./UpcomingRecurring.svelte";

    let { today }: { today: string } = $props();

    /** What each currency of a budget has spent so far this month, by category. */
    const spentByCurrency = $derived(
        new Map(
            [...new Set(finance.budgets.map((budget) => budget.currencyCode))].map((currency) => [
                currency,
                spentByCategory(finance.monthTransactions, currency),
            ]),
        ),
    );

    /** The budgets with this month's spending, the most used first. */
    const lines = $derived(
        finance.budgets
            .map((budget) => ({
                categoryId: budget.categoryId,
                name: finance.categoriesById.get(budget.categoryId)?.name ?? "Deleted category",
                budgetMinor: budget.amountMinor,
                currency: budget.currencyCode,
                spentMinor: spentByCurrency.get(budget.currencyCode)?.get(budget.categoryId) ?? 0,
            }))
            .sort(
                (a, b) =>
                    budgetProgress(b.spentMinor, b.budgetMinor).spentPercent -
                    budgetProgress(a.spentMinor, a.budgetMinor).spentPercent,
            ),
    );
</script>

<aside class="side" aria-label="Month overview">
    <section class="card">
        <h3>{formatMonth(finance.month)}</h3>
        <MonthSummary transactions={finance.monthTransactions} />
    </section>

    <section class="card">
        <h3>Budgets</h3>

        {#if lines.length === 0}
            <p class="empty">
                No budgets yet. <a href="/finance/budgets">Set a budget</a> to follow your spending.
            </p>
        {/if}

        <div class="bars">
            {#each lines as line (line.categoryId)}
                <BudgetBar
                    name={line.name}
                    spentMinor={line.spentMinor}
                    budgetMinor={line.budgetMinor}
                    currency={line.currency}
                />
            {/each}
        </div>
    </section>

    <section class="card">
        <UpcomingRecurring {today} />
    </section>
</aside>

<style>
    .side {
        display: flex;
        flex: none;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
    }

    @media (min-width: 64rem) {
        .side {
            flex: 0 0 20rem;
        }
    }

    .card {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-3) var(--space-4);
    }

    h3 {
        margin: 0;
        font-size: var(--text-sm);
    }

    .bars {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
