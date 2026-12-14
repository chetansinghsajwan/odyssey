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
        gap: 0.125rem;
        min-width: 0;
        padding: 0.75rem 1rem;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .l,
    .d {
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .v {
        font-size: var(--text-xl);
        font-weight: 700;
        font-variant-numeric: tabular-nums;
        overflow-wrap: anywhere;
    }
</style>
