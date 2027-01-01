<script lang="ts">
    import { categoryRows } from "#lib/finance/chart-bands.ts";
    import { categoryTable } from "#lib/finance/chart-tables.ts";
    import { finance } from "#lib/finance/current.ts";
    import { lookOf } from "#lib/finance/category-color.ts";
    import type { CategoryTotal } from "#lib/finance/report.ts";
    import CategoryBars from "./CategoryBars.svelte";
    import ChartCard from "@odyssey/mochi/components/charts/ChartCard.svelte";

    let { totals, periodTitle }: { totals: CategoryTotal[]; periodTitle: string } = $props();

    const look = (id: string | null) => lookOf(id, finance.categoriesById);
    const rows = $derived(categoryRows(totals, look));
</script>

<ChartCard
    title="Spending by category"
    sub={periodTitle}
    table={categoryTable(totals, (id) => look(id).name)}
    note="Each category keeps its color on every chart."
>
    <CategoryBars {rows} />
</ChartCard>
