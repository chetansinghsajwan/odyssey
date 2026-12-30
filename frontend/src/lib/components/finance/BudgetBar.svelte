<script lang="ts">
    import { Progress } from "bits-ui";
    import { budgetColors, budgetLabel, budgetProgress } from "#lib/finance/budgets.ts";

    let {
        name,
        spentMinor,
        budgetMinor,
        currency,
    }: { name: string; spentMinor: number; budgetMinor: number; currency?: string } = $props();

    const progress = $derived(budgetProgress(spentMinor, budgetMinor));
    const label = $derived(budgetLabel(spentMinor, budgetMinor, currency));
</script>

<div class="budget">
    <div class="top">
        <span>{name}</span>
        <span class="label" class:over={progress.state === "over"}>{label}</span>
    </div>

    <Progress.Root
        class="budget-track"
        value={Math.min(100, progress.spentPercent)}
        max={100}
        aria-label="{name} budget"
        aria-valuetext={label}
    >
        <i style:transform="scaleX({progress.barPercent / 100})" style:background={budgetColors[progress.state]}></i>
    </Progress.Root>
</div>

<style>
    .budget {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        font-size: var(--text-sm);
    }

    .top {
        display: flex;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .top > :first-child {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .label {
        color: var(--text-muted);
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
        transition: color 200ms var(--ease);
    }

    .label.over {
        color: var(--danger);
        font-weight: 600;
    }

    :global(.budget-track) {
        height: 8px;
        overflow: hidden;
        border-radius: 999px;
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }

    /* The bar eases to its new width when the spend or the budget changes, and the state change is colour only. */
    i {
        display: block;
        width: 100%;
        height: 100%;
        transform-origin: left;
        transition:
            transform 200ms var(--ease),
            background-color 200ms var(--ease);
    }
</style>
