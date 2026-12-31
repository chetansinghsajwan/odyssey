<script lang="ts">
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import type { Snippet } from "svelte";

    let {
        left,
        right,
        title,
        facts,
        children,
    }: {
        /** The buttons at the left end of the header, such as close. */
        left?: Snippet;
        /** The buttons at the right end of the header, such as a menu and save. */
        right?: Snippet;
        title: Snippet;
        /** The pills and the facts box: beside the main column on a wide screen, under the title on a phone. */
        facts: Snippet;
        children: Snippet;
    } = $props();
</script>

<!-- The layout inside the task dialog. The dialog keeps its size, so only these parts scroll. -->
<div class="frame">
    <DialogHeader {left} {right} />

    <div class="body">
        <div class="title">{@render title()}</div>
        <aside class="facts">{@render facts()}</aside>
        <div class="main">{@render children()}</div>
    </div>
</div>

<style>
    .frame {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .body {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: var(--space-8);
        min-height: 0;
        padding: var(--space-1) var(--space-4) max(var(--space-6), env(safe-area-inset-bottom));
        overflow-y: auto;
    }

    .title {
        display: flex;
        grid-area: title;
        align-items: center;
        justify-content: center;
        padding: var(--space-4) var(--space-2) 0;
    }

    .title :global(h2) {
        display: -webkit-box;
        width: 100%;
        margin: 0;
        overflow: hidden;
        font-size: var(--text-xl);
        font-weight: 600;
        line-height: 1.2;
        letter-spacing: -0.02em;
        text-align: center;
        overflow-wrap: anywhere;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 3;
        line-clamp: 3;
    }

    .main {
        display: flex;
        grid-area: main;
        flex-direction: column;
        gap: var(--space-8);
        min-width: 0;
    }

    .facts {
        display: flex;
        grid-area: facts;
        flex-direction: column;
        gap: var(--space-3);
    }

    /* The parts the view and the edit form share, so both read alike. */
    .frame :global(.section) {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .frame :global(.section h3) {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        margin: 0;
        color: var(--text);
        font-size: var(--text-md);
        font-weight: 600;
    }

    .frame :global(.section h3 .light) {
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 400;
        letter-spacing: 0;
    }

    .frame :global(.pills) {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .facts :global(.pills) {
        justify-content: center;
    }

    .frame :global(.pill) {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        height: 2rem;
        padding: 0 var(--space-3);
        border: 1px solid var(--border);
        border-radius: 999px;
        font-size: var(--text-sm);
    }

    .frame :global(.pill .dot) {
        width: 8px;
        height: 8px;
        border-radius: 50%;
    }

    .frame :global(.facts-box) {
        margin: 0;
        border-radius: 18px;
        background: var(--soft);
        font-size: var(--text-md);
    }

    .frame :global(.facts-box > div) {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        min-height: 3rem;
        padding: var(--space-2) var(--space-3);
    }

    .frame :global(.facts-box > div + div) {
        border-top: 1px solid var(--border);
    }

    .frame :global(.facts-box dt) {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-2);
        width: 6rem;
        color: var(--text-muted);
    }

    .frame :global(.facts-box dd) {
        display: flex;
        flex: 1;
        flex-wrap: wrap;
        justify-content: flex-end;
        gap: var(--space-1);
        min-width: 0;
        margin: 0;
        text-align: right;
    }

    .frame :global(.subtask-progress) {
        height: 4px;
        overflow: hidden;
        border-radius: 999px;
        background: var(--border);
    }

    .frame :global(.subtask-progress i) {
        display: block;
        width: 100%;
        height: 100%;
        background: var(--success);
        transform-origin: left;
        transition: transform 200ms var(--ease);
    }

    .frame :global(.tick) {
        display: flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 2rem;
        height: 2rem;
        padding: 0;
        border: 0;
        background: transparent;
        cursor: pointer;
    }

    .frame :global(.tick > span) {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 1rem;
        height: 1rem;
        box-sizing: border-box;
        border: 1.5px solid var(--text-muted);
        border-radius: 50%;
        background: var(--surface);
        color: #ffffff;
    }

    .frame :global(.tick.done > span) {
        border-color: var(--success);
        background: var(--success);
    }

    .frame :global(.none) {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-md);
    }

    .frame :global(.form-error) {
        margin: 0;
    }

    /* On a wide screen the dialog has a title band over two columns that scroll apart. */
    @media (min-width: 48rem) {
        .body {
            display: grid;
            grid-template:
                "title title" 8rem
                "main facts" minmax(0, 1fr)
                / minmax(0, 1fr) 23.75rem;
            gap: 0;
            padding: 0;
            overflow-y: visible;
        }

        .title {
            justify-content: normal;
            padding: 0 var(--space-8) var(--space-4);
        }

        .title :global(h2) {
            text-align: start;
            -webkit-line-clamp: 2;
            line-clamp: 2;
        }

        .main {
            padding: var(--space-1) var(--space-8) var(--space-8);
            overflow-y: auto;
        }

        .facts {
            padding: var(--space-1) var(--space-6) var(--space-8);
            overflow-y: auto;
        }

        .facts :global(.pills) {
            justify-content: normal;
        }
    }
</style>
