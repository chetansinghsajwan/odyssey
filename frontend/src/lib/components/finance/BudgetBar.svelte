<script lang="ts">
    import { budgetColors, budgetLabel, budgetProgress } from "#lib/finance/budgets.ts";

    let {
        name,
        spentMinor,
        budgetMinor,
    }: { name: string; spentMinor: number; budgetMinor: number } = $props();

    const progress = $derived(budgetProgress(spentMinor, budgetMinor));
    const label = $derived(budgetLabel(spentMinor, budgetMinor));
</script>

<div class="budget">
    <div class="top">
        <span>{name}</span>
        <span class="label" class:over={progress.state === "over"}>{label}</span>
    </div>

    <div
        class="track"
        role="progressbar"
        aria-label="{name} budget"
        aria-valuemin="0"
        aria-valuemax="100"
        aria-valuenow={Math.min(100, progress.spentPercent)}
        aria-valuetext={label}
    >
        <i style:width="{progress.barPercent}%" style:background={budgetColors[progress.state]}></i>
    </div>
</div>

<style>
    .budget {
        display: flex;
        flex-direction: column;
        gap: 0.3rem;
        font-size: 0.8125rem;
    }

    .top {
        display: flex;
        justify-content: space-between;
        gap: 0.5rem;
    }

    .label {
        color: var(--text-muted);
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
    }

    .label.over {
        color: var(--red);
        font-weight: 600;
    }

    .track {
        height: 8px;
        overflow: hidden;
        border-radius: 999px;
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }

    i {
        display: block;
        height: 100%;
        border-radius: 999px;
    }
</style>
