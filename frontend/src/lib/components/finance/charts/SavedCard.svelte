<script lang="ts">
    import { savedTable } from "#lib/finance/chart-tables.ts";
    import type { SavedPoint } from "#lib/finance/report.ts";
    import ChartCard from "./ChartCard.svelte";
    import Legend from "./Legend.svelte";
    import LineChart from "./LineChart.svelte";

    let { points, note }: { points: SavedPoint[]; note: string } = $props();
</script>

<ChartCard
    title="Saved so far"
    sub="running total of income minus expenses"
    table={savedTable(points)}
    {note}
>
    {#snippet legend()}
        <Legend items={[{ name: "Total saved", color: "var(--accent)" }]} />
    {/snippet}

    <LineChart {points} />
</ChartCard>
