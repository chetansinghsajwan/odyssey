<script lang="ts">
    import { savedLine } from "#lib/finance/chart-bands.ts";
    import { savedTable } from "#lib/finance/chart-tables.ts";
    import { formatCompactMoney } from "#lib/finance/money.ts";
    import type { SavedPoint } from "#lib/finance/report.ts";
    import ChartCard from "@odyssey/mochi/components/charts/ChartCard.svelte";
    import Legend from "@odyssey/mochi/components/charts/Legend.svelte";
    import LineChart from "@odyssey/mochi/components/charts/LineChart.svelte";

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

    <LineChart points={savedLine(points)} unit={100} formatTick={formatCompactMoney} />
</ChartCard>
