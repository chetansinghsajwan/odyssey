<script lang="ts">
    import type { Snippet } from "svelte";
    import { bandCenter, percentUp, type Scale } from "../../charts/geometry.ts";

    let {
        scale,
        count,
        labels,
        height = 190,
        formatTick = String,
        children,
    }: {
        scale: Scale;

        /** The number of bands the plot is divided into, for placing the labels. */
        count: number;

        /** The labels under the bands, by band index. */
        labels: { index: number; text: string }[];
        height?: number;

        /** Writes a gridline value, such as "1k". */
        formatTick?: (value: number) => string;
        children: Snippet;
    } = $props();

    /** Up to this many bands a label is as wide as its band and may wrap, as in "Dec so far". */
    const wrapLimit = 12;
</script>

<div class="plot" style:height="{height}px">
    {#each scale.ticks as tick (tick)}
        <div class="gl" class:base={tick === 0} style:bottom="{percentUp(tick, scale)}%">
            <span>{formatTick(tick)}</span>
        </div>
    {/each}

    {@render children()}

    {#each labels as label (label.index)}
        <div
            class="xl"
            class:nowrap={count > wrapLimit}
            style:left="{bandCenter(label.index, count)}%"
            style:width={count > wrapLimit ? undefined : `${100 / count}%`}
        >
            {label.text}
        </div>
    {/each}
</div>

<style>
    .plot {
        position: relative;
        margin: var(--space-2) 0 var(--space-8) var(--space-8);
    }

    .gl {
        position: absolute;
        right: 0;
        left: 0;
        height: 0;
        border-top: 1px solid color-mix(in srgb, var(--border) 70%, transparent);
    }

    .gl.base {
        border-top-color: var(--border);
    }

    .gl span {
        position: absolute;
        top: -8px;
        left: -2.5rem;
        width: 2.125rem;
        color: var(--text-muted);
        font-size: var(--text-2xs);
        font-variant-numeric: tabular-nums;
        text-align: right;
    }

    .xl {
        position: absolute;
        top: 100%;
        margin-top: var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-2xs);
        line-height: 1.2;
        text-align: center;
        transform: translateX(-50%);
    }

    .xl.nowrap {
        white-space: nowrap;
    }
</style>
