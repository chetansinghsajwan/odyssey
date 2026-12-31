<script lang="ts">
    import { formatDayMonth } from "@odyssey/mochi/dates.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import type { ReportRange } from "#lib/finance/range.ts";
    import {
        categoryOrder,
        monthlyPoints,
        runningTotal,
        stackedMonths,
        totalsOf,
    } from "#lib/finance/report.ts";
    import type { ReportBucket } from "#lib/finance/types.ts";
    import IncomeExpensesCard from "./IncomeExpensesCard.svelte";
    import SavedCard from "./SavedCard.svelte";
    import StackedCategoryCard from "./StackedCategoryCard.svelte";

    let {
        buckets,
        range,
        today,
    }: { buckets: ReportBucket[]; range: ReportRange; today: string } = $props();

    const points = $derived(monthlyPoints(buckets, today));
    const saved = $derived(runningTotal(buckets, today));
    const order = $derived(categoryOrder(buckets));
    const stacked = $derived(stackedMonths(buckets, order, today));
    const totals = $derived(totalsOf(buckets));

    const runningMonthNote = $derived(
        range.isRunning ? `The last month ends at ${formatDayMonth(range.to)} so far, shown lighter.` : "",
    );
    const savedNote = $derived(
        `${formatMoney(totals.netMinor, { decimals: false, sign: "always" })} saved from ${formatDayMonth(range.from)} to ${formatDayMonth(range.to)}.`,
    );
</script>

<div class="grid2">
    <IncomeExpensesCard {points} note={runningMonthNote} />
    <SavedCard points={saved} note={savedNote} />
</div>

<StackedCategoryCard months={stacked} {order} />

<style>
    /* Two columns when both fit at 22rem, else one. The max() keeps it from ever making a third. */
    .grid2 {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(max(min(100%, 22rem), (100% - var(--space-3)) / 2), 1fr));
        gap: var(--space-3);
    }
</style>
