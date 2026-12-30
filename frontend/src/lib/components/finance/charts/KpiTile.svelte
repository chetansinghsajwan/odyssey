<script lang="ts">
    import type { Kpi } from "#lib/finance/report.ts";

    let { kpi }: { kpi: Kpi } = $props();
</script>

<div class="kpi">
    <span class="l">{kpi.label}</span>
    <span class="v" style:color={kpi.color}>{kpi.value}</span>
    <span class="d">{kpi.note}</span>
</div>

<style>
    .kpi {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .l,
    .d {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .v {
        font-size: var(--text-xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
        overflow-wrap: anywhere;
    }
</style>
