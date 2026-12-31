<script lang="ts">
    import Repeat from "@lucide/svelte/icons/repeat";
    import { useActions } from "#lib/calendar/actions.ts";
    import { describeItem } from "#lib/calendar/format.ts";
    import type { MoneyItem } from "#lib/calendar/items.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";

    let { item, date }: { item: MoneyItem; date: IsoDate } = $props();

    const actions = useActions();

    const isDue = $derived(item.kind === "due");
    const label = $derived(describeItem(item, date));

    /** Opens the transaction, or the dialog that confirms or skips a due one. */
    function open() {
        if (item.kind === "due") {
            actions.openDue(item.id);
        } else {
            actions.openTransaction(item.id);
        }
    }
</script>

<button
    class="chip {item.direction}"
    class:due={isDue}
    type="button"
    data-chip={item.key}
    title={label}
    aria-label={label}
    onclick={open}
>
    {#if isDue}
        <Repeat size={11} aria-hidden="true" />
    {/if}
    <span class="title">{item.title}</span>
    <span class="amount">{item.amountText}</span>
</button>

<style>
    .chip {
        display: flex;
        width: 100%;
        min-width: 0;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-1);
        border: 1px solid var(--border);
        border-radius: 5px;
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-sm);
        line-height: 1.3;
        text-align: left;
        cursor: pointer;
    }

    @media (hover: hover) {
        .chip:hover {
            border-color: var(--text-muted);
        }
    }

    /* A recurring transaction that is due has not happened yet, so it is outlined, not filled. */
    .chip.due {
        border-style: dashed;
        border-color: var(--text-muted);
        background: transparent;
    }

    .title {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .amount {
        flex: none;
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .chip.income .amount {
        color: var(--success);
    }

    .chip.transfer .amount,
    .chip.transfer {
        color: var(--text-muted);
    }
</style>
