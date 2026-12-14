<script lang="ts">
    import { onMount } from "svelte";
    import BudgetRow from "#lib/components/finance/BudgetRow.svelte";
    import MonthNav from "#lib/components/finance/MonthNav.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { monthEnd, monthOf, monthStart, todayDate, type IsoMonth } from "#lib/finance/dates.ts";
    import { formatInr } from "#lib/finance/money.ts";
    import { categoryTotals } from "#lib/finance/report.ts";

    let month = $state<IsoMonth>(monthOf(todayDate()));
    let spent = $state(new Map<string | null, number>());
    let message = $state<string | null>(null);
    let latest = 0;

    const budgeted = $derived(finance.budgets.reduce((sum, b) => sum + b.amountMinor, 0));
    const budgetedSpent = $derived(
        finance.budgets.reduce((sum, b) => sum + (spent.get(b.categoryId) ?? 0), 0),
    );

    /** Loads what the month spent in each category, which the bars are drawn against. */
    async function load(next: IsoMonth) {
        const request = ++latest;

        month = next;
        message = null;

        const answer = await finance.getReport({
            from: monthStart(next),
            to: monthEnd(next),
            granularity: "month",
        });

        if (request !== latest) {
            return;
        }

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        spent = new Map(
            categoryTotals(answer.data.buckets).map((total) => [total.categoryId, total.expenseMinor]),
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
                {formatInr(budgeted, { decimals: false })} budgeted,
                {formatInr(budgetedSpent, { decimals: false })} spent
            </p>
        {/if}
    </div>

    {#if message}
        <p class="form-error" role="alert">
            Could not load this month's spending: {message}
            <button class="link-button" type="button" onclick={() => load(month)}>Try again</button>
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
                    spentMinor={spent.get(category.id) ?? 0}
                />
            {/each}
        </ul>
    {/if}
</section>

<style>
    .page {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        max-width: 56rem;
    }

    .controls {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem 1.5rem;
    }

    .total,
    .muted {
        max-width: 70ch;
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
    }

    .form-error {
        margin: 0;
    }

    .list {
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        list-style: none;
    }
</style>
