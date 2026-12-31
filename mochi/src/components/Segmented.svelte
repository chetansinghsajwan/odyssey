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
    import { ToggleGroup } from "bits-ui";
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
        tone?: "solid" | "soft" | "raised";
        /** Called when a button is chosen. Links navigate by themselves, so they never call it. */
        onchange?: (value: T) => void;
    } = $props();
</script>

{#snippet content(option: SegmentedOption<string>)}
    {#if option.icon}
        <option.icon size={14} aria-hidden="true" />
    {/if}
    {option.label}
{/snippet}

{#if options.some((option) => option.href !== undefined)}
    <nav class="seg {tone}" aria-label={label}>
        <SlideHighlight selector='[data-state="on"]' wobble />
        {#each options as option (option.value)}
            <a href={option.href} data-state={option.value === value ? "on" : "off"} aria-current={option.value === value ? "page" : undefined}>
                {@render content(option)}
            </a>
        {/each}
    </nav>
{:else}
    <ToggleGroup.Root
        type="single"
        class="seg {tone}"
        aria-label={label}
        {value}
        onValueChange={(next) => next && onchange?.(next as T)}
    >
        <SlideHighlight selector='[data-state="on"]' wobble />
        {#each options as option (option.value)}
            <ToggleGroup.Item value={option.value} class="seg-item">
                {@render content(option)}
            </ToggleGroup.Item>
        {/each}
    </ToggleGroup.Root>
{/if}

<style>
    :global(.seg) {
        position: relative;
        display: flex;
        gap: var(--space-1);
        padding: var(--space-1);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--bg);
        --highlight-radius: 999px;
    }

    :global(.seg.solid) {
        --highlight: var(--accent);
    }

    :global(.seg.soft) {
        --highlight: color-mix(in srgb, var(--accent) 16%, transparent);
    }

    /* A white tab lifted off a soft track. */
    :global(.seg.raised) {
        gap: 0;
        border-color: transparent;
        background: var(--soft);
        --highlight: var(--surface);
        --highlight-shadow: 0 1px 3px rgb(12 43 53 / 12%);
    }

    :global(.seg.raised .seg-item),
    .seg.raised a {
        padding: var(--space-2) var(--space-3);
    }

    :global(.seg-item),
    .seg a {
        position: relative;
        z-index: 1;
        display: inline-flex;
        flex: 1;
        align-items: center;
        justify-content: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-3);
        border: 0;
        border-radius: 999px;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 500;
        text-decoration: none;
        white-space: nowrap;
        cursor: pointer;
    }

    @media (hover: hover) {
        :global(.seg-item:hover:not([data-state="on"])),
        .seg a:hover:not([data-state="on"]) {
            color: var(--text);
        }
    }

    :global(.seg.solid [data-state="on"]) {
        color: var(--accent-text);
    }

    :global(.seg.soft [data-state="on"]) {
        color: var(--accent);
    }

    :global(.seg.raised [data-state="on"]) {
        color: var(--text);
        font-weight: 600;
    }

    @media (pointer: coarse) {
        :global(.seg-item),
        .seg a {
            min-height: 2.75rem;
        }
    }
</style>
