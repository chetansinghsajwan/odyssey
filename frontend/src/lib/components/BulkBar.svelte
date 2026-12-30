<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { arrive, leave } from "#lib/motion.ts";

    let {
        count,
        noun,
        message = null,
        onclear,
        children,
    }: {
        /** How many items are picked. */
        count: number;

        /** What the items are called, in the singular, such as "task". */
        noun: string;

        /** The result of the last action, shown after the actions. */
        message?: string | null;

        onclear: () => void;

        /** The actions. */
        children: Snippet;
    } = $props();
</script>

<div class="dock">
    <div class="bar" role="region" aria-label="Bulk actions" in:arrive out:leave>
        <button class="icon-button" type="button" aria-label="Clear the selection" onclick={onclear}>
            <X size={16} aria-hidden="true" />
        </button>

        <span class="count">{count} {count === 1 ? noun : `${noun}s`} selected</span>

        <div class="actions">{@render children()}</div>

        {#if message}
            <span class="note" role="status">{message}</span>
        {/if}
    </div>
</div>

<style>
    /* The dock centers the bar in the content area and lets clicks pass through around it. */
    .dock {
        position: fixed;
        right: 0;
        bottom: 5.5rem;
        left: 0;
        z-index: 15;
        display: flex;
        justify-content: center;
        padding: 0 var(--space-4);
        pointer-events: none;
    }

    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
        max-width: 100%;
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--text-muted);
        border-radius: var(--radius-large);
        background: var(--surface);
        pointer-events: auto;
    }

    .count {
        font-weight: 600;
    }

    .actions {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
    }

    .note {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    /* On a wide screen the dock sits beside the sidebar and lower, with no bottom tabs under it. */
    @media (min-width: 48rem) {
        .dock {
            bottom: 1.25rem;
            left: 13rem;
        }
    }
</style>
