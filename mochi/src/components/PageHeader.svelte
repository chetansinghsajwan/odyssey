<script lang="ts">
    import type { Snippet } from "svelte";

    let {
        title,
        detail,
        detailBeside = false,
        views,
        phoneViews = false,
        phoneTools,
        actions,
    }: {
        title: string;
        /** A short fact shown after the date, such as the time tracked today. Unlike the date alone, it stays on a wide screen. */
        detail?: string;
        /** On a wide screen, puts the detail beside the title instead of under it. */
        detailBeside?: boolean;
        /** The switch between the views of the page, shown after the title. */
        views?: Snippet;
        /** Keeps the views on a phone too, as a full-width row under the title band. */
        phoneViews?: boolean;
        /**
         * The icon buttons of the phone's top bar, such as filters, a view menu and add. On a phone
         * they stand in for the views row and the actions.
         */
        phoneTools?: Snippet;
        /** The buttons and fields at the end of the row, on a wide screen. */
        actions?: Snippet;
    } = $props();
</script>

<header class="bar">
    <div class="heading" class:beside={detailBeside}>
        <h1>{title}</h1>
        <div class="date" class:has-detail={detail !== undefined}>{new Date().toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short" })}{detail ? ` · ${detail}` : ""}</div>
    </div>

    {#if views}
        <div class="views" class:phone-hidden={phoneTools !== undefined && !phoneViews}>{@render views()}</div>
    {/if}

    <span class="grow"></span>

    {#if actions || phoneTools}
        <div class="actions">
            {#if phoneTools}
                <span class="phone-tools">{@render phoneTools()}</span>
            {/if}
            {#if actions}
                <span class="wide-actions">{@render actions()}</span>
            {/if}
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
        height: 15rem;
        text-align: center;
    }

    h1 {
        min-width: 0;
        margin: 0;
        font-size: var(--text-3xl);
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

    /* On a phone the tools sit in the top bar, at its right end. */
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

    .wide-actions {
        display: none;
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

        .heading.beside {
            display: flex;
            flex-direction: row;
            align-items: baseline;
            gap: var(--space-3);
        }

        .beside h1 {
            min-width: 0;
        }

        .date:not(.has-detail),
        .phone-tools {
            display: none;
        }

        .date {
            font-size: var(--text-sm);
        }

        .wide-actions {
            display: contents;
        }

        .views {
            width: auto;
        }

        .views.phone-hidden {
            display: block;
        }

        /* The actions fill the rest of the row from its end, and drop to their own row only when
           even their smallest size does not fit. */
        .actions {
            position: static;
            z-index: auto;
            flex: 1 1 0;
            justify-content: flex-end;
            gap: var(--space-3);
        }
    }
</style>
