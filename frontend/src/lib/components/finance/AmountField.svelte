<script lang="ts">
    import { currencyDigits, currencySymbol, parseAmount } from "#lib/finance/money.ts";
    import type { TransactionKind } from "#lib/finance/types.ts";

    let {
        value = $bindable(),
        kind,
        currency,
    }: { value: string; kind: TransactionKind; currency: string } = $props();

    const parsed = $derived(parseAmount(value, currency));
    const problem = $derived(value.trim() !== "" && !parsed.ok ? parsed.message : null);
    const isEmpty = $derived(!parsed.ok || parsed.minor === 0);
</script>

<div class="field">
    <label for="tx-amount">Amount</label>

    <div class="amount" class:invalid={problem !== null}>
        <span class="cur" aria-hidden="true">{currencySymbol(currency)}</span>
        <input
            id="tx-amount"
            class="val"
            class:empty={isEmpty}
            class:income={kind === "income"}
            type="text"
            inputmode="decimal"
            autocomplete="off"
            placeholder={currencyDigits(currency) === 0 ? "0" : "0.00"}
            aria-invalid={problem !== null}
            aria-describedby={problem ? "tx-amount-problem" : undefined}
            bind:value
        />
        <span class="code">{currency}</span>
    </div>

    {#if problem}
        <p id="tx-amount-problem" class="problem" role="alert">{problem}</p>
    {/if}
</div>

<style>
    .field {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
    }

    label {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .amount {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
    }

    .amount:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    .amount.invalid {
        border-color: var(--danger);
        outline: 1px solid var(--danger);
        outline-offset: 0;
    }

    .cur {
        color: var(--text-muted);
        font-size: var(--text-lg);
    }

    .val {
        flex: 1;
        min-width: 0;
        padding: 0;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-2xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .val.empty {
        color: var(--text-muted);
    }

    .val.income:not(.empty) {
        color: var(--success);
    }

    .code {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .problem {
        margin: 0;
        color: var(--danger);
        font-size: var(--text-sm);
    }
</style>
