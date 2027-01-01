<script lang="ts">
    import type { Snippet } from "svelte";

    let {
        columnWidth,
        children,
    }: {
        /** How wide a column is on a wide screen, as a CSS length. Columns grow to fill spare room. */
        columnWidth?: string;
        /** The columns, each a BoardColumn. */
        children: Snippet;
    } = $props();
</script>

<!--
    A board: columns of cards side by side. On a phone it shows one column at a time: a swipe glides
    to the next column and settles on it, and the cards scroll inside their column.

    The page sets how tall it is: `--board-height` on a phone, and `--board-max-height` on a wide
    screen, where the board scrolls inside that room so the column titles can stay at its top.
-->
<div class="board" style:--column-width={columnWidth}>
    {@render children()}
</div>

<style>
    .board {
        display: flex;
        flex: 1;
        gap: var(--space-3);
        min-width: 0;
        height: var(--board-height, 100%);
        padding-bottom: var(--space-4);
        overflow-x: auto;
        overscroll-behavior-x: contain;
        scroll-snap-type: x mandatory;
        scroll-behavior: smooth;
    }

    /* A box that scrolls sideways also scrolls up and down, so the titles could not stick to the page. */
    @media (min-width: 48rem) {
        .board {
            height: auto;
            max-height: var(--board-max-height, none);
            overflow-y: auto;
            scroll-snap-type: none;
        }
    }
</style>
