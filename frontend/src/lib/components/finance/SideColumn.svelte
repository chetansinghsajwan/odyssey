<script lang="ts">
    import { budgetProgress } from "#lib/finance/budgets.ts";
    import { finance } from "#lib/finance/current.ts";
    import { spentByCategory } from "#lib/finance/transactions.ts";
    import BudgetBar from "./BudgetBar.svelte";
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
    <section class="budgets" aria-labelledby="budgets-title">
        <h3 id="budgets-title">Budgets <a href="/finance/budgets">See all</a></h3>

        <div class="card bars">
        {#if lines.length === 0}
            <p class="empty">
                No budgets yet. <a href="/finance/budgets">Set a budget</a> to follow your spending.
            </p>
        {/if}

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

    <UpcomingRecurring {today} />
</aside>

<style>
    .side {
        display: flex;
        flex: none;
        flex-direction: column;
        gap: var(--space-6);
        min-width: 0;
    }

    @media (min-width: 64rem) {
        .side {
            flex: 0 0 22.5rem;
        }
    }

    .budgets {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    h3 {
        display: flex;
        justify-content: space-between;
        margin: 0;
        padding: 0 var(--space-1);
        font-size: var(--text-md);
    }

    h3 a {
        font-size: var(--text-sm);
        font-weight: 500;
        text-decoration: none;
    }

    /* A rounded white card like the day groups, without the form card's border. */
    .bars {
        display: flex;
        flex-direction: column;
        gap: 14px;
        padding: var(--space-4);
        border: 0;
        border-radius: 18px;
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
