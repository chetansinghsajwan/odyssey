<script lang="ts">
    import type { Tooltip } from "#lib/finance/chart-bands.ts";

    let {
        tooltip,
        left,
        bottom,
    }: {
        tooltip: Tooltip;

        /** Where the middle of the tip is, as a CSS length from the left of the plot. */
        left: string;

        /** Where the foot of the tip is, as a CSS length from the bottom of the plot. */
        bottom: string;
    } = $props();
</script>

<div class="tip" role="status" style:left style:bottom>
    <b>{tooltip.title}</b>
    {#each tooltip.lines as line (line)}
        <span>{line}</span>
    {/each}
</div>

<style>
    .tip {
        position: absolute;
        z-index: 3;
        display: flex;
        flex-direction: column;
        padding: var(--space-1) var(--space-2);
        border-radius: var(--radius);
        background: var(--text);
        color: var(--surface);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
        line-height: 1.3;
        white-space: nowrap;
        pointer-events: none;
        transform: translate(-50%, -6px);
    }

    b {
        font-size: var(--text-sm);
    }
</style>
