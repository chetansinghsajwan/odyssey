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
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 0.75rem;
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

    .actions :global(.button) {
        font-size: var(--text-sm);
    }

    @media (max-width: 48rem) {
        h1 {
            min-width: 0;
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
