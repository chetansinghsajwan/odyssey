<script lang="ts">
    import { formatCompactMoney } from "#lib/finance/money.ts";
    import { dailyBands } from "#lib/finance/chart-bands.ts";
    import { dailyTable } from "#lib/finance/chart-tables.ts";
    import { finance } from "#lib/finance/current.ts";
    import type { DailyPoint } from "#lib/finance/report.ts";
    import ChartCard from "@odyssey/mochi/components/charts/ChartCard.svelte";
    import ColumnChart from "@odyssey/mochi/components/charts/ColumnChart.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";

    let {
        points,
        today,
        leftOutId,
        leftOutOptions,
        onleaveout,
    }: {
        points: DailyPoint[];
        today: string;
        leftOutId: string;

        /** The categories that can be left out, which are the ones with spending. */
        leftOutOptions: { value: string; label: string }[];
        onleaveout: (categoryId: string) => void;
    } = $props();

    const bands = $derived(dailyBands(points, today));
    const leftOutName = $derived(finance.categoriesById.get(leftOutId)?.name ?? "");
</script>

<ChartCard
    title="Daily spending"
    sub={leftOutName ? `${leftOutName} left out` : ""}
    table={dailyTable(points)}
    note={leftOutName
        ? `${leftOutName} is left out of this chart, so one big payment does not hide the rest.`
        : "Leave out a category to stop one big payment hiding the rest."}
>
    {#snippet actions()}
        <Select
            variant="chip"
            caption="Leave out"
            value={leftOutId}
            options={[{ value: "", label: "None" }, ...leftOutOptions]}
            onchange={onleaveout}
        />
    {/snippet}

    <ColumnChart {bands} mode="grouped" unit={100} formatTick={formatCompactMoney} />
</ChartCard>
