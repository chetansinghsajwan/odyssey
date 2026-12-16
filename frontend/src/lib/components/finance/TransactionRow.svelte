<script lang="ts">
    import { finance } from "#lib/finance/current.ts";
    import { rowView } from "#lib/finance/row.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import CategoryBadge from "./CategoryBadge.svelte";
    import TransferBadge from "./TransferBadge.svelte";

    let {
        tx,
        selected,
        onopen,
    }: { tx: Transaction; selected: boolean; onopen: (tx: Transaction) => void } = $props();

    const row = $derived(rowView(tx, finance.lookup));
</script>

<button
    class="tx"
    class:selected
    type="button"
    aria-current={selected ? "true" : undefined}
    onclick={() => onopen(tx)}
>
    {#if tx.kind === "transfer"}
        <TransferBadge />
    {:else}
        <CategoryBadge name={row.categoryName} color={row.color} />
    {/if}

    <span class="text">
        <span class="who">{row.title}</span>
        <span class="sub">{row.subtitle}</span>
    </span>

    <span class="amount {row.tone}">{row.amount}</span>
</button>

<style>
    .tx {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        width: 100%;
        min-height: 3.25rem;
        padding: 0.375rem 0.875rem;
        border: 0;
        background: transparent;
        color: var(--text);
        text-align: left;
        cursor: pointer;
    }

    /* The row sits flush in a clipped card, so the focus ring goes inside it. */
    .tx:focus-visible {
        outline-offset: -2px;
    }

    .tx:hover {
        background: color-mix(in srgb, var(--text) 4%, transparent);
    }

    .tx.selected {
        position: relative;
        background: color-mix(in srgb, var(--accent) 12%, transparent);
    }

    .tx.selected::before {
        position: absolute;
        inset: 0 auto 0 0;
        width: 3px;
        background: var(--accent);
        content: "";
    }

    .text {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .who {
        overflow: hidden;
        font-size: var(--text-md);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .sub {
        overflow: hidden;
        color: var(--text-muted);
        font-size: var(--text-xs);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .amount {
        font-weight: 600;
        font-variant-numeric: tabular-nums;
        text-align: right;
        white-space: nowrap;
    }

    .amount.income {
        color: var(--green);
    }

    .amount.transfer {
        color: var(--text-muted);
    }
</style>
