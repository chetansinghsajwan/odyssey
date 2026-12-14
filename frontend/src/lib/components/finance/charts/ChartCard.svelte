<script lang="ts">
    import type { Snippet } from "svelte";
    import type { TableData } from "#lib/finance/chart-tables.ts";
    import DataTable from "./DataTable.svelte";
    import Segmented from "../Segmented.svelte";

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

    let view = $state<"chart" | "table">("chart");
</script>

<section class="card">
    <header class="ch">
        <h2>{title}{#if sub}<span class="sub">{sub}</span>{/if}</h2>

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
        {@render children()}

        {#if note}
            <p class="note">{note}</p>
        {/if}
    {/if}
</section>

<style>
    .card {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        min-width: 0;
        padding: 0.875rem 1rem;
    }

    .ch {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
    }

    h2 {
        flex: 1;
        margin: 0;
        font-size: 0.875rem;
    }

    .sub {
        margin-left: 0.375rem;
        color: var(--text-muted);
        font-size: 0.75rem;
        font-weight: 400;
    }

    .note {
        margin: 0;
        color: var(--text-muted);
        font-size: 0.75rem;
    }
</style>
