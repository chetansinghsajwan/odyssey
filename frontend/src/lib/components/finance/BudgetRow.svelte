<script lang="ts">
    import Trash from "@lucide/svelte/icons/trash";
    import Check from "@lucide/svelte/icons/check";
    import { budgetProgress } from "#lib/finance/budgets.ts";
    import { categoryColor } from "#lib/finance/category-color.ts";
    import { currencyOptions } from "#lib/finance/currencies.ts";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { currencySymbol, formatMoney, minorToText, parseAmount } from "#lib/finance/money.ts";
    import type { Budget, Category } from "#lib/finance/types.ts";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import BudgetBar from "./BudgetBar.svelte";
    import CategoryBadge from "./CategoryBadge.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    let {
        category,
        budget,
        spentByCurrency,
    }: {
        category: Category;
        budget: Budget | undefined;

        /** What the month spent in each category, by currency, from the finance report. */
        spentByCurrency: Map<string, Map<string | null, number>>;
    } = $props();

    /** The currency the budget is in, or the workspace's for a category without one. */
    const savedCurrency = $derived(budget?.currencyCode ?? displayCurrency.code);
    const spentMinor = $derived(spentByCurrency.get(savedCurrency)?.get(category.id) ?? 0);

    let text = $state("");
    let currency = $state("");
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    const saved = $derived(budget ? minorToText(budget.amountMinor, budget.currencyCode) : "");
    const isChanged = $derived(text.trim() !== saved || currency !== savedCurrency);
    const currencies = $derived(
        currencyOptions(
            [...finance.accounts.map((account) => account.currencyCode), ...finance.budgets.map((b) => b.currencyCode)],
            currency,
            true,
        ),
    );
    const progress = $derived(budget ? budgetProgress(spentMinor, budget.amountMinor) : null);

    // Follow the saved amount when it changes from elsewhere, such as after a save.
    $effect(() => {
        text = saved;
        currency = savedCurrency;
    });

    /** Saves the typed amount as this category's monthly budget. */
    async function save(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        const parsed = parseAmount(text, currency);
        if (!parsed.ok) {
            message = parsed.message;

            return;
        }

        if (parsed.minor <= 0) {
            message = "A budget must be above zero. Choose Remove budget to drop it.";

            return;
        }

        isBusy = true;
        const answer = await finance.putBudget(category.id, parsed.minor, currency);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;
        }
    }

    /** Removes the budget of this category. */
    async function remove() {
        message = null;
        isBusy = true;

        const answer = await finance.deleteBudget(category.id);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;
        }
    }
</script>

<li class="row">
    <div class="who">
        <CategoryBadge name={category.name} color={categoryColor(category.colorIndex)} size={28} />
        <span class="name">{category.name}</span>
    </div>

    <div class="bar">
        {#if budget}
            <BudgetBar
                name={category.name}
                {spentMinor}
                budgetMinor={budget.amountMinor}
                currency={budget.currencyCode}
            />
        {:else}
            <span class="none">
                No budget set.
                {spentMinor > 0
                    ? `${formatMoney(spentMinor, { decimals: false, currency: savedCurrency })} spent this month.`
                    : "Enter an amount to set one."}
            </span>
        {/if}
    </div>

    <form class="edit" onsubmit={save}>
        <label class="amount">
            <span class="sr-only">Monthly budget for {category.name}</span>
            <span aria-hidden="true">{currencySymbol(currency)}</span>
            <input
                type="text"
                inputmode="decimal"
                autocomplete="off"
                placeholder="0"
                bind:value={text}
            />
        </label>

        <Select
            variant="compact"
            label="Currency for {category.name}"
            options={currencies}
            bind:value={currency}
        />

        <IconButton
            icon={Check}
            label="{budget ? 'Save budget' : 'Set budget'} for {category.name}"
            kind="primary"
            type="submit"
            disabled={isBusy || !isChanged || text.trim() === ""}
        />

        {#if budget}
            <IconButton icon={Trash} label="Remove budget for {category.name}" kind="danger" disabled={isBusy} onclick={remove} />
        {/if}
    </form>

    {#if message}
        <p class="form-error msg" role="alert">{message}</p>
    {/if}

    <span class="sr-only" aria-live="polite">
        {progress ? `${progress.spentPercent}% of the budget used` : ""}
    </span>
</li>

<style>
    .row {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        align-items: center;
        gap: var(--space-2) var(--space-4);
        padding: var(--space-3) var(--row-pad);
        border-bottom: 1px solid var(--border);
    }

    .row:last-child {
        border-bottom: 0;
    }

    .who {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-width: 0;
    }

    .name {
        overflow: hidden;
        font-weight: 600;
        font-size: var(--text-md);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .none {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .edit {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
    }

    .amount {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: 0 var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text-muted);
    }

    .amount:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .amount input {
        width: 6.5rem;
        padding: var(--space-2) 0;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-variant-numeric: tabular-nums;
        text-align: right;
    }

    .msg {
        grid-column: 1 / -1;
        margin: 0;
        font-size: var(--text-sm);
    }

    .sr-only {
        position: absolute;
        width: 1px;
        height: 1px;
        overflow: hidden;
        clip-path: inset(50%);
        white-space: nowrap;
    }

    /* The list on the budgets page is the container: one column when narrow, three when there is room. */
    @container (min-width: 40rem) {
        .row {
            grid-template-columns: 11rem minmax(0, 1fr) auto;
        }
    }
</style>
