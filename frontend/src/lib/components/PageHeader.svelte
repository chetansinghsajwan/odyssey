<script lang="ts">
    import type { Snippet } from "svelte";
    import { formatLongDay } from "#lib/tasks/format.ts";

    let {
        title,
        views,
        phoneTools,
        actions,
    }: {
        title: string;
        /** The switch between the views of the page, shown after the title. */
        views?: Snippet;
        /**
         * Round buttons for the phone's top bar, such as filters and a view menu, before the actions.
         * When given, they stand in for the views row on a phone.
         */
        phoneTools?: Snippet;
        /** The buttons and fields at the end of the row. */
        actions?: Snippet;
    } = $props();
</script>

<header class="bar">
    <div class="heading">
        <h1>{title}</h1>
        <div class="date">{formatLongDay(new Date())}</div>
    </div>

    {#if views}
        <div class="views" class:phone-hidden={phoneTools !== undefined}>{@render views()}</div>
    {/if}

    <span class="grow"></span>

    {#if actions || phoneTools}
        <div class="actions">
            {#if phoneTools}
                <span class="phone-tools">{@render phoneTools()}</span>
            {/if}
            {@render actions?.()}
        </div>
    {/if}
</header>

<style>
    /* On a phone the header is not sticky: the title band scrolls away under the top bar. */
    /* No z-index either: in a flex or grid parent it would trap the fixed actions under the top bar. */
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-3);
        padding: 0 0 var(--space-3);
        background: var(--bg);
    }

    /* A tall band with the page's name centered and large, and today's date under it. */
    .heading {
        display: flex;
        flex: 1 1 100%;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: var(--space-1);
        height: 10rem;
        text-align: center;
    }

    h1 {
        min-width: 0;
        margin: 0;
        font-size: var(--text-2xl);
        font-weight: 400;
        line-height: 1.15;
    }

    .date {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .views {
        width: 100%;
    }

    .views.phone-hidden,
    .grow {
        display: none;
    }

    .phone-tools {
        display: contents;
    }

    /* The page's buttons move up into the top bar, as round icons at its right end. */
    .actions {
        position: fixed;
        top: max(0.75rem, env(safe-area-inset-top));
        right: 1rem;
        z-index: 11;
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    .actions :global(button:not(.icon-button)) {
        font-size: var(--text-sm);
    }

    /* A key hint is no use without a keyboard, and a fine pointer is the best sign of one. */
    @media (hover: none), (pointer: coarse) {
        .actions :global(kbd) {
            display: none;
        }
    }

    /*
     * The round buttons restyle the shared button styles only on a phone. Written mobile-first,
     * the wide layout would have to restate every button style it undoes.
     */
    @media (width < 48rem) {
        /* The main action is a filled circle; the rest are bordered circles, as in the top bar. */
        .actions :global(button:not(.icon-button)),
        .actions :global(a),
        .actions :global(.round) {
            display: flex;
            flex: none;
            align-items: center;
            justify-content: center;
            width: 2.75rem;
            height: 2.75rem;
            padding: 0;
            border-radius: 50%;
        }

        .actions :global(a),
        .actions :global(.round),
        .actions :global(button.quiet) {
            border: 1px solid var(--border);
            background: var(--surface);
            color: var(--text);
        }

        .actions :global(.round.on),
        .actions :global(.round[data-state="open"]) {
            border-color: var(--accent);
            color: var(--accent);
        }

        .actions :global(button:not(.icon-button) > svg),
        .actions :global(a > svg) {
            width: 1.25rem;
            height: 1.25rem;
        }

        .actions :global(kbd) {
            display: none;
        }

        /* The button's words stay for screen readers. */
        .actions :global(.action-label) {
            position: absolute;
            width: 1px;
            height: 1px;
            overflow: hidden;
            clip-path: inset(50%);
            white-space: nowrap;
        }
    }

    /*
     * On a wide screen the header stays at the top of the screen while the page scrolls under it.
     * It covers the page's top padding (1.5rem) and sticks at the screen's edge, so it never moves
     * when the page starts to scroll.
     */
    @media (min-width: 48rem) {
        .bar {
            position: sticky;
            top: var(--bar-height, 0px);
            z-index: 4;
            margin: calc(-1 * var(--space-6)) 0 0;
            padding-top: var(--space-6);
        }

        .heading {
            display: block;
            flex: 0 1 auto;
            height: auto;
            text-align: start;
        }

        /* The same width on every page keeps the switch in the same place. */
        h1 {
            min-width: 6rem;
            font-size: var(--text-lg);
            font-weight: 600;
            line-height: 1.25;
        }

        .date,
        .phone-tools {
            display: none;
        }

        .views {
            width: auto;
        }

        .views.phone-hidden,
        .grow {
            display: block;
        }

        .grow {
            flex: 1;
        }

        .actions {
            position: static;
            z-index: auto;
            flex-wrap: wrap;
            gap: var(--space-3);
        }
    }
</style>
