<script lang="ts">
    import { formatCompactMoney } from "#lib/finance/money.ts";
    import { monthlyBands } from "#lib/finance/chart-bands.ts";
    import { monthLabel, monthlyTable } from "#lib/finance/chart-tables.ts";
    import type { MonthPoint } from "#lib/finance/report.ts";
    import ChartCard from "@odyssey/mochi/components/charts/ChartCard.svelte";
    import ColumnChart from "@odyssey/mochi/components/charts/ColumnChart.svelte";
    import Legend from "@odyssey/mochi/components/charts/Legend.svelte";

    let { points, note }: { points: MonthPoint[]; note: string } = $props();

    const bands = $derived(
        monthlyBands(points, (point) => monthLabel(point.start, point.isRunning)),
    );
</script>

<ChartCard title="Income and expenses" sub="by month" table={monthlyTable(points)} {note}>
    {#snippet legend()}
        <Legend
            items={[
                { name: "Income", color: "var(--success)" },
                { name: "Expenses", color: "var(--c1)" },
            ]}
        />
    {/snippet}

    <ColumnChart {bands} mode="grouped" height={200} maxLabels={12} unit={100} formatTick={formatCompactMoney} />
</ChartCard>
