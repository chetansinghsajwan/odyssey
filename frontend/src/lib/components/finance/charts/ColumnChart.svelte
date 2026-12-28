<script lang="ts">
    import { bandsMax, type Band, type ColumnMode } from "#lib/finance/chart-bands.ts";
    import {
        bandCenter,
        columnHeight,
        labelledIndexes,
        niceScale,
    } from "#lib/finance/chart-geometry.ts";
    import ChartTip from "./ChartTip.svelte";
    import Plot from "./Plot.svelte";

    let {
        bands,
        mode,
        height = 190,
        maxLabels = 16,
        maxColumnWidth = 24,
    }: {
        bands: Band[];
        mode: ColumnMode;
        height?: number;

        /** The most labels under the bands, so a month of days does not crowd. */
        maxLabels?: number;

        /** The widest a column grows, in pixels. */
        maxColumnWidth?: number;
    } = $props();

    let active = $state<number | null>(null);

    const scale = $derived(niceScale(0, bandsMax(bands, mode)));
    const labels = $derived(
        labelledIndexes(bands.length, maxLabels).map((index) => ({
            index,
            text: bands[index]?.label ?? "",
        })),
    );

    /** Adds up the parts of a band, which is the height of its stacked column. */
    function totalOf(band: Band): number {
        return band.parts.reduce((sum, part) => sum + part.value, 0);
    }

    /** How far up the plot the top of a band reaches, in percent. */
    function topOf(band: Band): number {
        const tallest = mode === "stacked" ? totalOf(band) : Math.max(0, ...band.parts.map((p) => p.value));

        return columnHeight(tallest, scale);
    }

    const activeBand = $derived(active === null ? undefined : bands[active]);
    const showTotals = $derived(mode === "stacked" && bands.length <= 8);
</script>

<Plot {scale} count={bands.length} {labels} {height}>
    {#each bands as band, index (band.key)}
        <button
            class="band"
            type="button"
            style:left="{(index / bands.length) * 100}%"
            style:width="{100 / bands.length}%"
            aria-label="{band.tooltip.title}, {band.tooltip.lines.join(', ')}"
            onmouseenter={() => (active = index)}
            onmouseleave={() => (active = null)}
            onfocus={() => (active = index)}
            onblur={() => (active = null)}
        >
            {#if mode === "stacked"}
                <span
                    class="stack"
                    style:height="{topOf(band)}%"
                    style:max-width="{maxColumnWidth}px"
                >
                    {#each band.parts as part, partIndex (partIndex)}
                        <span
                            class="seg"
                            class:last={partIndex === band.parts.length - 1}
                            class:faded={part.isFaded}
                            style:height="{(part.value / Math.max(1, totalOf(band))) * 100}%"
                            style:background={part.color}
                        ></span>
                    {/each}
                </span>
            {:else}
                <span class="cols" style:max-width="{maxColumnWidth * band.parts.length + 4 * (band.parts.length - 1)}px">
                    {#each band.parts as part, partIndex (partIndex)}
                        <span
                            class="col"
                            class:faded={part.isFaded}
                            style:height="{columnHeight(part.value, scale)}%"
                            style:min-height={part.value > 0 ? "2px" : undefined}
                            style:background={part.color}
                        ></span>
                    {/each}
                </span>
            {/if}
        </button>

        {#if showTotals && band.totalLabel}
            <span
                class="vl"
                style:left="{bandCenter(index, bands.length)}%"
                style:bottom="{topOf(band)}%"
            >
                {band.totalLabel}
            </span>
        {/if}
    {/each}

    {#if activeBand && active !== null}
        <ChartTip
            tooltip={activeBand.tooltip}
            left="{Math.min(88, Math.max(12, bandCenter(active, bands.length)))}%"
            bottom="{topOf(activeBand)}%"
        />
    {/if}
</Plot>

<style>
    .band {
        position: absolute;
        top: 0;
        bottom: 0;
        display: flex;
        align-items: flex-end;
        justify-content: center;
        padding: 0 6%;
        border: 0;
        border-radius: 4px 4px 0 0;
        background: transparent;
        cursor: default;
    }

    .band:hover,
    .band:focus-visible {
        background: color-mix(in srgb, var(--text) 5%, transparent);
    }

    .cols {
        display: flex;
        align-items: flex-end;
        gap: 4px;
        width: 100%;
        height: 100%;
    }

    /* Columns ease to a new height when the data under them changes. They do not play on first paint. */
    .col {
        flex: 1;
        min-width: 1px;
        border-radius: 4px 4px 0 0;
        transition: height 200ms var(--ease);
    }

    .stack {
        display: flex;
        flex-direction: column-reverse;
        width: 100%;
        transition: height 200ms var(--ease);
    }

    .seg {
        display: block;
        box-sizing: border-box;
        border-top: 2px solid var(--surface);
        transition: height 200ms var(--ease);
    }

    .seg.last {
        border-radius: 4px 4px 0 0;
    }

    .faded {
        opacity: 0.55;
    }

    .vl {
        position: absolute;
        margin-bottom: 3px;
        color: var(--text);
        font-size: var(--text-2xs);
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
        pointer-events: none;
        transition: bottom 200ms var(--ease);
        transform: translateX(-50%);
    }
</style>
