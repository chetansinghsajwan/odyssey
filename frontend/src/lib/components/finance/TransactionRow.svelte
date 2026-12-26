<script lang="ts">
    import { ask } from "#lib/confirm/current.ts";
    import Check from "@lucide/svelte/icons/check";
    import Copy from "@lucide/svelte/icons/copy";
    import Trash from "@lucide/svelte/icons/trash";
    import { rightClick } from "#lib/context-menu/action.ts";
    import { copyText } from "#lib/context-menu/clipboard.ts";
    import type { MenuItem } from "#lib/context-menu/items.ts";
    import { finance } from "#lib/finance/current.ts";
    import { rowView } from "#lib/finance/row.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { transactionSelection } from "#lib/selection/current.ts";
    import CategoryBadge from "./CategoryBadge.svelte";
    import TransferBadge from "./TransferBadge.svelte";

    let {
        tx,
        selected,
        onopen,
    }: {
        tx: Transaction;
        selected: boolean;
        onopen: (tx: Transaction, event: MouseEvent) => void;
    } = $props();

    const picked = $derived(transactionSelection.has(tx.id));

    const row = $derived(rowView(tx, finance.lookup));

    /** The right-click menu: copy the payee or the amount, or delete the transaction. */
    function menu(): MenuItem[] {
        return [
            { type: "item", label: "Copy title", icon: Copy, onselect: async () => void (await copyText(row.title)) },
            { type: "item", label: "Copy amount", icon: Copy, onselect: async () => void (await copyText(row.amount)) },
            { type: "separator" },
            {
                type: "item",
                label: "Delete",
                icon: Trash,
                danger: true,
                onselect: async () => {
                    if (await ask(`Delete "${row.title}"? This cannot be undone.`)) {
                        await finance.deleteTransaction(tx.id);
                    }
                },
            },
        ];
    }
</script>

<div class="wrap">
<button
    class="pick"
    type="button"
    role="checkbox"
    aria-checked={picked}
    aria-label="Select {row.title}"
    onclick={() => transactionSelection.toggle(tx.id)}
>
    {#if picked}
        <Check size={11} strokeWidth={3} aria-hidden="true" />
    {/if}
</button>
<button
    class="tx"
    use:rightClick={menu}
    class:selected
    class:picked
    type="button"
    aria-current={selected ? "true" : undefined}
    onclick={(event) => onopen(tx, event)}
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
</div>

<style>
    .wrap {
        display: flex;
        align-items: center;
    }

    /* A checkbox to pick the row for a bulk edit, for touch screens where there is no shift-click. */
    .pick {
        display: none;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 1.25rem;
        height: 1.25rem;
        margin-left: 0.875rem;
        padding: 0;
        border: 1.5px solid var(--text-muted);
        border-radius: 50%;
        background: var(--surface);
        color: var(--accent-text);
        cursor: pointer;
    }

    .pick[aria-checked="true"] {
        border-color: var(--accent);
        background: var(--accent);
    }

    @media (pointer: coarse) {
        .pick {
            display: inline-flex;
        }
    }

    .tx {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        flex: 1;
        min-width: 0;
        user-select: none;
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

    .tx.picked {
        background: color-mix(in srgb, var(--accent) 12%, transparent);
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
