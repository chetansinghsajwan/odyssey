<script lang="ts">
    import { stackedBands } from "#lib/finance/chart-bands.ts";
    import { monthLabel, stackedTable } from "#lib/finance/chart-tables.ts";
    import { lookOf } from "#lib/finance/category-color.ts";
    import { finance } from "#lib/finance/current.ts";
    import type { StackedMonth } from "#lib/finance/report.ts";
    import ChartCard from "./ChartCard.svelte";
    import ColumnChart from "./ColumnChart.svelte";
    import Legend from "./Legend.svelte";

    let { months, order }: { months: StackedMonth[]; order: (string | null)[] } = $props();

    const look = (id: string | null) => lookOf(id, finance.categoriesById);
    const bands = $derived(
        stackedBands(months, look, (month) => monthLabel(month.start, month.isRunning)),
    );
    const legendItems = $derived(order.map((id) => look(id)));
</script>

<ChartCard
    title="Where the money went"
    sub="expenses by category, by month"
    table={stackedTable(months, order, (id) => look(id).name)}
>
    {#snippet legend()}
        <Legend items={legendItems} />
    {/snippet}

    <ColumnChart {bands} mode="stacked" height={210} maxLabels={12} maxColumnWidth={76} />
</ChartCard>
