<script lang="ts" module>
    import type { Component } from "svelte";

    /** One choice. With an `href` it is a link to another page, otherwise a button. */
    export type SegmentedOption<T extends string> = {
        value: T;
        label: string;
        icon?: Component<{ size?: number; "aria-hidden"?: boolean | "true" | "false" }>;
        href?: string;
    };
</script>

<script lang="ts" generics="T extends string">
    import SlideHighlight from "./SlideHighlight.svelte";

    let {
        options,
        value,
        label,
        tone = "solid",
        onchange,
    }: {
        options: SegmentedOption<T>[];
        value: T;
        label: string;
        tone?: "solid" | "soft";
        /** Called when a button is chosen. Links navigate by themselves, so they never call it. */
        onchange?: (value: T) => void;
    } = $props();
</script>

<div class="seg {tone}" role="group" aria-label={label}>
    <SlideHighlight selector=".on" />

    {#each options as option (option.value)}
        {@const on = option.value === value}
        {#if option.href !== undefined}
            <a class:on href={option.href} aria-current={on ? "page" : undefined}>
                {#if option.icon}
                    <option.icon size={14} aria-hidden="true" />
                {/if}
                {option.label}
            </a>
        {:else}
            <button type="button" class:on aria-pressed={on} onclick={() => onchange?.(option.value)}>
                {#if option.icon}
                    <option.icon size={14} aria-hidden="true" />
                {/if}
                {option.label}
            </button>
        {/if}
    {/each}
</div>

<style>
    .seg {
        position: relative;
        display: flex;
        gap: 2px;
        padding: 2px;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        --highlight-radius: 6px;
    }

    .solid {
        --highlight: var(--accent);
    }

    .soft {
        --highlight: color-mix(in srgb, var(--accent) 16%, transparent);
    }

    button,
    a {
        position: relative;
        display: inline-flex;
        flex: 1;
        align-items: center;
        justify-content: center;
        gap: 0.375rem;
        padding: 0.3rem 0.75rem;
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 500;
        text-decoration: none;
        white-space: nowrap;
        cursor: pointer;
    }

    button:hover:not(.on),
    a:hover:not(.on) {
        color: var(--text);
    }

    .solid .on {
        color: var(--accent-text);
    }

    .soft .on {
        color: var(--accent);
    }

    @media (pointer: coarse) {
        button,
        a {
            min-height: 2.25rem;
        }
    }
</style>
