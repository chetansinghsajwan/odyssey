<script lang="ts">
    import type { Snippet } from "svelte";
    import type { TableData } from "#lib/finance/chart-tables.ts";
    import DataTable from "./DataTable.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";

    let {
        title,
        sub = "",
        table,
        note = "",
        actions,
        legend,
        children,
    }: {
        title: string;
        sub?: string;

        /** The same numbers as the chart, shown by the Table choice. */
        table: TableData;
        note?: string;
        actions?: Snippet;
        legend?: Snippet;
        children: Snippet;
    } = $props();

    const titleId = $props.id();

    let view = $state<"chart" | "table">("chart");
</script>

<section class="card" aria-labelledby={titleId}>
    <header class="ch">
        <h2 id={titleId}>{title}{#if sub}<span class="sub">{sub}</span>{/if}</h2>

        {@render actions?.()}

        <Segmented
            tone="soft"
            label="{title} view"
            value={view}
            options={[
                { value: "chart", label: "Chart" },
                { value: "table", label: "Table" },
            ]}
            onchange={(next) => (view = next)}
        />
    </header>

    {#if view === "table"}
        <DataTable data={table} caption={title} />
    {:else}
        {@render legend?.()}

        <div class="plot" role="group" aria-label="{title} chart">
            {@render children()}
        </div>

        {#if note}
            <p class="note">{note}</p>
        {/if}
    {/if}
</section>

<style>
    .card {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        min-width: 0;
        padding: var(--space-3) var(--space-4);
    }

    .ch {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    h2 {
        flex: 1;
        margin: 0;
        font-size: var(--text-md);
    }

    .sub {
        margin-left: var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 400;
    }

    .plot {
        min-width: 0;
    }

    .note {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
