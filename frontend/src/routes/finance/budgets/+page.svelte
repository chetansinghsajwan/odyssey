<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { onMount } from "svelte";
    import BudgetRow from "#lib/components/finance/BudgetRow.svelte";
    import MonthNav from "@odyssey/mochi/components/MonthNav.svelte";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { monthEnd, monthOf, monthStart, todayDate, type IsoMonth } from "@odyssey/mochi/dates.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { categoryTotals } from "#lib/finance/report.ts";

    let month = $state<IsoMonth>(monthOf(todayDate()));
    /** What the month spent in each category, for each currency a budget is in. */
    let spent = $state(new Map<string, Map<string | null, number>>());
    let message = $state<string | null>(null);
    let latest = 0;

    /** The budgets in the workspace's currency, the only ones that can be added up. */
    const mainBudgets = $derived(finance.budgets.filter((b) => b.currencyCode === displayCurrency.code));
    const budgeted = $derived(mainBudgets.reduce((sum, b) => sum + b.amountMinor, 0));
    const budgetedSpent = $derived(
        mainBudgets.reduce((sum, b) => sum + (spent.get(b.currencyCode)?.get(b.categoryId) ?? 0), 0),
    );

    /** Loads what the month spent in each category, which the bars are drawn against. */
    async function load(next: IsoMonth) {
        const request = ++latest;

        month = next;
        message = null;

        const currencies = [...new Set([displayCurrency.code, ...finance.budgets.map((b) => b.currencyCode)])];
        const answers = await Promise.all(
            currencies.map((currencyCode) =>
                finance.getReport({
                    from: monthStart(next),
                    to: monthEnd(next),
                    granularity: "month",
                    currencyCode,
                }),
            ),
        );

        if (request !== latest) {
            return;
        }

        const failed = answers.find((answer) => !answer.ok);
        if (failed && !failed.ok) {
            message = failed.message;

            return;
        }

        spent = new Map(
            currencies.map((currencyCode, index) => {
                const answer = answers[index];
                const buckets = answer?.ok ? answer.data.buckets : [];

                return [
                    currencyCode,
                    new Map(categoryTotals(buckets).map((total) => [total.categoryId, total.expenseMinor])),
                ];
            }),
        );
    }

    onMount(() => {
        void load(month);
    });
</script>

<section class="page" aria-label="Budgets">
    <div class="controls">
        <MonthNav {month} onchange={load} />

        {#if finance.budgets.length > 0}
            <p class="total">
                {formatMoney(budgeted, { decimals: false })} budgeted,
                {formatMoney(budgetedSpent, { decimals: false })} spent
            </p>
        {/if}
    </div>

    {#if message}
        <p class="form-error" role="alert">
            Could not load this month's spending: {message}
            <Button kind="link" onclick={() => load(month)}>Try again</Button>
        </p>
    {/if}

    {#if finance.categories.length === 0}
        <p class="muted">
            There are no categories yet. <a href="/finance/manage">Add a category</a>, then give it a budget here.
        </p>
    {:else}
        <p class="muted">
            A budget is the most to spend in a category each month. The bar turns yellow from 90
            percent and red when the budget is exceeded.
        </p>

        <ul class="list">
            {#each finance.categories as category (category.id)}
                <BudgetRow
                    {category}
                    budget={finance.budgets.find((b) => b.categoryId === category.id)}
                    spentByCurrency={spent}
                />
            {/each}
        </ul>
    {/if}
</section>

<style>
    .page {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        max-width: 56rem;
    }

    .controls {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-3) var(--space-6);
    }

    .total,
    .muted {
        max-width: 65ch;
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
    }

    .form-error {
        margin: 0;
    }

    /* BudgetRow lays itself out by the width of this list. */
    .list {
        container-type: inline-size;
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        list-style: none;
    }
</style>
