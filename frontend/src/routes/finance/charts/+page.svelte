<script lang="ts">
    import { onMount } from "svelte";
    import ChartControls from "#lib/components/finance/charts/ChartControls.svelte";
    import ChartsOverview from "#lib/components/finance/charts/ChartsOverview.svelte";
    import ChartsTrends from "#lib/components/finance/charts/ChartsTrends.svelte";
    import { Charts } from "#lib/finance/charts.svelte.ts";
    import { finance } from "#lib/finance/current.ts";

    const charts = new Charts(finance);

    const buckets = $derived(charts.report?.buckets ?? []);

    onMount(() => {
        void charts.load();
    });
</script>

<div class="charts">
    <ChartControls {charts} />

    {#if charts.range.isEmpty}
        <p class="muted">This period has not started yet. Pick an earlier period to see charts.</p>
    {:else if charts.state === "failed"}
        <div class="card">
            <p class="form-error" role="alert">{charts.message}</p>
            <button class="button" type="button" onclick={() => charts.load()}>Try again</button>
        </div>
    {:else if charts.state !== "ready" || charts.report === null}
        <p class="muted">Loading…</p>
    {:else if charts.range.view === "overview"}
        <ChartsOverview
            {buckets}
            previousBuckets={charts.previousReport?.buckets ?? null}
            previousLabel={charts.previous?.label ?? null}
            range={charts.range}
            today={charts.today}
            showBudgets={charts.choice.kind === "month"}
            leftOutId={charts.leftOutId}
            onleaveout={(id) => (charts.leftOutId = id)}
        />
    {:else}
        <ChartsTrends {buckets} range={charts.range} today={charts.today} />
    {/if}
</div>

<style>
    .charts {
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    .muted {
        margin: 0;
        color: var(--text-muted);
    }
</style>
