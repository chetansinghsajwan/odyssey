<script lang="ts">
    import { labelledIndexes, linePoints, niceScale } from "../../charts/geometry.ts";
    import type { LineDatum } from "../../charts/types.ts";
    import ChartTip from "./ChartTip.svelte";
    import Plot from "./Plot.svelte";

    let {
        points,
        height = 200,
        unit = 1,
        formatTick,
    }: {
        points: LineDatum[];
        height?: number;

        /** The unit the gridline step is rounded in, as for `niceScale`. */
        unit?: number;
        formatTick?: (value: number) => string;
    } = $props();

    /** Up to this many points every point carries its value, and beyond it only the ends do. */
    const labelAllLimit = 6;

    let active = $state<number | null>(null);

    const totals = $derived(points.map((point) => point.value));
    const scale = $derived(niceScale(Math.min(0, ...totals), Math.max(0, ...totals), 4, unit));
    const placed = $derived(linePoints(totals, scale));
    const line = $derived(placed.map((p) => `${p.x},${100 - p.y}`).join(" "));
    const labels = $derived(
        labelledIndexes(points.length, 12).map((index) => ({
            index,
            text: points[index]?.label ?? "",
        })),
    );

    /** Returns true when a point carries its value as a label. */
    function isLabelled(index: number): boolean {
        return points.length <= labelAllLimit || index === 0 || index === points.length - 1;
    }
</script>

<Plot {scale} count={points.length} {labels} {height} {formatTick}>
    <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
        <polyline points={line} vector-effect="non-scaling-stroke" />
    </svg>

    {#each placed as place, index (index)}
        <span
            class="dot"
            class:running={points[index]?.isRunning}
            style:left="{place.x}%"
            style:bottom="{place.y}%"
        ></span>

        {#if isLabelled(index)}
            <span class="vl" style:left="{place.x}%" style:bottom="{place.y}%">
                {points[index]?.valueLabel}
            </span>
        {/if}
    {/each}

    {#each points as point, index (point.key)}
        <button
            class="hit"
            type="button"
            style:left="{(index / points.length) * 100}%"
            style:width="{100 / points.length}%"
            aria-label="{point.tooltip.title}, {point.tooltip.lines.join(', ')}"
            onmouseenter={() => (active = index)}
            onmouseleave={() => (active = null)}
            onfocus={() => (active = index)}
            onblur={() => (active = null)}
        ></button>
    {/each}

    {#if active !== null && points[active] && placed[active]}
        <ChartTip
            tooltip={points[active].tooltip}
            left="{Math.min(88, Math.max(12, placed[active].x))}%"
            bottom="calc({placed[active].y}% + 14px)"
        />
    {/if}
</Plot>

<style>
    svg {
        position: absolute;
        inset: 0;
        width: 100%;
        height: 100%;
        overflow: visible;
    }

    polyline {
        fill: none;
        stroke: var(--accent);
        stroke-width: 2;
        stroke-linejoin: round;
        stroke-linecap: round;
    }

    .dot {
        position: absolute;
        width: 10px;
        height: 10px;
        border: 2px solid var(--surface);
        border-radius: 999px;
        background: var(--accent);
        box-sizing: content-box;
        transform: translate(-50%, 50%);
    }

    .dot.running {
        background: var(--surface);
        border-color: var(--accent);
        width: 8px;
        height: 8px;
    }

    .vl {
        position: absolute;
        margin-bottom: var(--space-3);
        color: var(--text);
        font-size: var(--text-2xs);
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
        pointer-events: none;
        transform: translateX(-50%);
    }

    .hit {
        position: absolute;
        top: 0;
        bottom: 0;
        padding: 0;
        border: 0;
        background: transparent;
        cursor: default;
    }

    .hit:focus-visible {
        background: color-mix(in srgb, var(--text) 5%, transparent);
    }

    @media (hover: hover) {
        .hit:hover {
            background: color-mix(in srgb, var(--text) 5%, transparent);
        }
    }
</style>
