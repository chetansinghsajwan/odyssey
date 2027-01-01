<script lang="ts">
    import { formatMoney } from "#lib/finance/money.ts";
    import type { CategoryRow } from "#lib/finance/chart-bands.ts";
    import type { Tooltip } from "@odyssey/mochi/charts/types.ts";
    import ChartTip from "@odyssey/mochi/components/charts/ChartTip.svelte";

    let { rows }: { rows: CategoryRow[] } = $props();

    let active = $state<number | null>(null);

    const largest = $derived(Math.max(1, ...rows.map((row) => row.amountMinor)));

    /** Returns the width of a bar in percent of the track, as a share of the largest category. */
    function widthOf(row: CategoryRow): number {
        return Math.round((row.amountMinor / largest) * 1000) / 10;
    }

    /** Returns the tooltip of a bar. */
    function tooltipOf(row: CategoryRow): Tooltip {
        return {
            title: formatMoney(row.amountMinor),
            lines: [`${row.name}, ${row.sharePercent}% of spending`],
        };
    }
</script>

{#if rows.length === 0}
    <p class="empty">No spending in this period. Pick another period or add an expense.</p>
{/if}

<ul class="cats">
    {#each rows as row, index (row.key)}
        <li
            class="cat"
            onmouseenter={() => (active = index)}
            onmouseleave={() => (active = null)}
        >
            <span class="name">{row.name}</span>
            <span class="cell">
                <span class="track" style:width="{widthOf(row)}%" style:background={row.color}></span>

                {#if active === index}
                    <ChartTip tooltip={tooltipOf(row)} left="{widthOf(row)}%" bottom="100%" />
                {/if}
            </span>
            <span class="amt">{formatMoney(row.amountMinor)}</span>
            <span class="pct">{row.sharePercent}%</span>
        </li>
    {/each}
</ul>

<style>
    .cats {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    /* A narrow list leaves out the share and tightens the columns. */
    .cats {
        container-type: inline-size;
    }

    .cat {
        display: grid;
        grid-template-columns: 5.5rem minmax(0, 1fr) 5rem;
        align-items: center;
        gap: var(--space-2);
        font-size: var(--text-sm);
    }

    .name {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .cell {
        position: relative;
        display: block;
    }

    .track {
        display: block;
        height: 12px;
        border-radius: 0 4px 4px 0;
    }

    .amt {
        font-variant-numeric: tabular-nums;
        text-align: right;
    }

    .pct {
        display: none;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
        text-align: right;
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    @container (min-width: 26rem) {
        .cat {
            grid-template-columns: 7.25rem minmax(0, 1fr) 5.75rem 2.5rem;
        }

        .pct {
            display: block;
        }
    }
</style>
