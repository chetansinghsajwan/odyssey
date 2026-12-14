<script lang="ts">
    import { pathOf, routeArrow } from "#lib/gantt/arrows.ts";
    import { type ArrowLink, rowHeight } from "#lib/gantt/rows.ts";

    let {
        links,
        width,
        height,
    }: { links: ArrowLink[]; width: number; height: number } = $props();

    const arrows = $derived(
        links.map((link) => ({
            id: link.dependency.id,
            path: pathOf(routeArrow(link.dependency.type, link.from, link.to, rowHeight)),
        })),
    );
</script>

<svg class="arrows" {width} {height} aria-hidden="true">
    <defs>
        <marker id="gantt-arrowhead" viewBox="0 0 8 8" refX="6" refY="4" markerWidth="7" markerHeight="7" orient="auto">
            <path d="M1 1L6 4L1 7" class="head" />
        </marker>
    </defs>

    {#each arrows as arrow (arrow.id)}
        <path d={arrow.path} class="line" marker-end="url(#gantt-arrowhead)" />
    {/each}
</svg>

<style>
    .arrows {
        position: absolute;
        top: 0;
        left: 0;
        z-index: 3;
        pointer-events: none;
    }

    .line {
        fill: none;
        stroke: var(--text-muted);
        stroke-width: 1.5;
    }

    .head {
        fill: none;
        stroke: var(--text-muted);
        stroke-width: 1.5;
        stroke-linecap: round;
        stroke-linejoin: round;
    }
</style>
