<script lang="ts">
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import Copy from "@lucide/svelte/icons/copy";
    import Trash from "@lucide/svelte/icons/trash";
    import { rightClick } from "@odyssey/mochi/context-menu/action.ts";
    import { hold } from "@odyssey/mochi/selection/hold.ts";
    import { copyText } from "#lib/context-menu/clipboard.ts";
    import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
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
    class="tx"
    use:rightClick={menu}
    use:hold={() => transactionSelection.toggle(tx.id)}
    class:selected
    class:picked
    type="button"
    aria-current={selected ? "true" : undefined}
    onclick={(event) => onopen(tx, event)}
>
    {#if tx.kind === "transfer"}
        <TransferBadge size={40} />
    {:else}
        <CategoryBadge name={row.categoryName} color={row.color} size={40} />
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

    .tx {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        flex: 1;
        min-width: 0;
        user-select: none;
        min-height: 4rem;
        padding: var(--space-2) var(--space-4);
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

    @media (hover: hover) {
        .tx:hover {
            background: color-mix(in srgb, var(--text) 4%, transparent);
        }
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
        font-size: var(--text-sm);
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
        color: var(--success);
    }

    .amount.transfer {
        color: var(--text-muted);
    }
</style>
