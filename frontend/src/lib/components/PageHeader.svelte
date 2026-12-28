<script lang="ts">
    import type { Snippet } from "svelte";

    let {
        title,
        views,
        actions,
    }: {
        title: string;
        /** The switch between the views of the page, shown after the title. */
        views?: Snippet;
        /** The buttons and fields at the end of the row. */
        actions?: Snippet;
    } = $props();
</script>

<header class="bar">
    <h1>{title}</h1>

    {#if views}
        <div class="views">{@render views()}</div>
    {/if}

    <span class="grow"></span>

    {#if actions}
        <div class="actions">{@render actions()}</div>
    {/if}
</header>

<style>
    /*
     * The header stays at the top of the screen while the page scrolls under it. It covers the
     * page's top padding (1.5rem) and sticks at the screen's edge, so it never moves when the page
     * starts to scroll.
     */
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem;
        position: sticky;
        top: var(--bar-height, 0px);
        z-index: 4;
        margin: -1.5rem 0 0;
        padding: 1.5rem 0 0.75rem;
        background: var(--bg);
    }

    /* The same width on every page keeps the switch in the same place. */
    h1 {
        min-width: 6rem;
        margin: 0;
        font-size: var(--text-lg);
    }

    .grow {
        flex: 1;
    }

    .actions {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem;
    }

    .actions :global(button:not(.icon-button)) {
        font-size: var(--text-sm);
    }

    @media (max-width: 48rem) {
        /* The phone's top bar already shows the name of the page, so the heading is for screen readers only. */
        h1 {
            position: absolute;
            width: 1px;
            height: 1px;
            overflow: hidden;
            clip-path: inset(50%);
            white-space: nowrap;
        }

        .views {
            order: 3;
            width: 100%;
        }

        .actions {
            order: 2;
            flex: 1;
            justify-content: flex-end;
        }
    }
</style>
