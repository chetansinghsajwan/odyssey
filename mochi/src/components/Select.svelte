<script lang="ts" module>
    /** One choice in a dropdown. A `color` (1 to 6, the category colors) puts a dot before it. */
    export type SelectOption<T extends string> = { value: T; label: string; color?: number };
</script>

<script lang="ts" generics="T extends string">
    import Check from "@lucide/svelte/icons/check";
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import { Select } from "bits-ui";

    let {
        value = $bindable(),
        options,
        label,
        caption,
        variant = "field",
        active = false,
        grow = false,
        onchange,
    }: {
        value: T;
        options: SelectOption<T>[];
        /** The name a screen reader announces, when the dropdown has no label around it. */
        label?: string;
        /** A word shown before the chosen option in a chip, such as "Status". */
        caption?: string;
        /** A field fills its form row, a compact one sits in a toolbar row, and a chip is a small pill in a toolbar. */
        variant?: "field" | "compact" | "chip";
        /** Marks a chip whose choice is not the first, which means a filter is on. */
        active?: boolean;
        /** Lets a compact dropdown take the spare width of its row. */
        grow?: boolean;
        onchange?: (value: T) => void;
    } = $props();

    const chosen = $derived(options.find((option) => option.value === value));
</script>

{#snippet dot(color: number)}
    <i class="dot" style:background="var(--c{color})" aria-hidden="true"></i>
{/snippet}

<Select.Root
    type="single"
    items={options}
    {value}
    onValueChange={(next) => {
        value = next as T;
        onchange?.(value);
    }}
>
    <Select.Trigger class="select as-{variant}{grow ? ' grow' : ''}{variant === 'chip' && active ? ' active' : ''}" aria-label={label ?? caption}>
        {#if chosen?.color !== undefined}
            {@render dot(chosen.color)}
        {/if}
        {#if variant === "chip" && caption}
            <span class="caption">{caption}</span>
        {/if}
        <span class="current">{chosen?.label}</span>
        <ChevronDown class="chevron" size={16} aria-hidden="true" />
    </Select.Trigger>

    <Select.Portal>
        <Select.Content class="select-popup" sideOffset={4} align="start">
            <Select.Viewport>
                {#each options as option (option.value)}
                    <Select.Item class="select-option" value={option.value} label={option.label}>
                        {#snippet children({ selected })}
                            {#if option.color !== undefined}
                                {@render dot(option.color)}
                            {/if}
                            {option.label}
                            {#if selected}
                                <Check class="tick" size={16} aria-hidden="true" />
                            {/if}
                        {/snippet}
                    </Select.Item>
                {/each}
            </Select.Viewport>
        </Select.Content>
    </Select.Portal>
</Select.Root>

<style>
    :global(.select) {
        display: inline-flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        color: var(--text);
        font: inherit;
        text-align: left;
        white-space: nowrap;
        cursor: pointer;
    }

    :global(.select .current) {
        overflow: hidden;
        text-overflow: ellipsis;
    }

    :global(.select .chevron) {
        flex: none;
        color: var(--text-muted);
        transition: rotate var(--motion);
    }

    :global(.select[data-state="open"] .chevron) {
        rotate: 180deg;
    }

    :global(.select .dot) {
        flex: none;
        width: 0.625rem;
        height: 0.625rem;
        border-radius: 50%;
    }

    /* A field matches the text inputs of a form. */
    :global(.select.as-field) {
        width: 100%;
        padding: var(--space-2) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--field);
    }

    /* A compact dropdown is a field for a toolbar row: smaller, and only as wide as its text. */
    :global(.select.as-compact) {
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--field);
        font-size: var(--text-sm);
    }

    :global(.select.grow) {
        flex: 1 1 8rem;
        min-width: 0;
    }

    :global(.select.as-field:focus-visible),
    :global(.select.as-compact:focus-visible) {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    /* A chip is a pill in a toolbar, with the name of the filter in front. */
    :global(.select.as-chip) {
        gap: var(--space-1);
        max-width: 14rem;
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.select.as-chip .current) {
        font-weight: 600;
    }

    :global(.select.as-chip.active) {
        border-color: var(--accent);
        color: var(--accent);
    }

    :global(.select.as-chip:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }

    :global(.select-popup) {
        z-index: 70;
        min-width: max(var(--bits-select-anchor-width), 9rem);
        max-height: min(20rem, var(--bits-select-content-available-height, 60dvh));
        padding: var(--space-1);
        overflow-y: auto;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-md);
        outline: none;
    }

    :global(.select-option) {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-2) var(--space-2);
        border-radius: 6px;
        cursor: pointer;
        user-select: none;
    }

    :global(.select-option[data-highlighted]) {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
    }

    :global(.select-option[data-selected]) {
        color: var(--accent);
        font-weight: 600;
    }

    :global(.select-option .dot) {
        width: 0.625rem;
        height: 0.625rem;
        border-radius: 50%;
    }

    :global(.select-option .tick) {
        margin-left: auto;
        color: var(--accent);
    }

    @media (pointer: coarse) {
        :global(.select-option) {
            min-height: 2.75rem;
        }
    }
</style>
