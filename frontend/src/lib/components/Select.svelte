<script lang="ts" module>
    /** One choice in a dropdown. A `color` (1 to 6, the category colors) puts a dot before it. */
    export type SelectOption<T extends string> = { value: T; label: string; color?: number };
</script>

<script lang="ts" generics="T extends string">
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

    /** The color of the chosen option, which shows as a dot before the dropdown. */
    const chosenColor = $derived(options.find((option) => option.value === value)?.color);

    /** Keeps the choice and tells the parent. The select reports its value as text, which is always one of the options. */
    function choose(event: Event & { currentTarget: HTMLSelectElement }) {
        value = event.currentTarget.value as T;
        onchange?.(value);
    }
</script>

<!-- A native select, so phones keep their own pickers and the keyboard and screen readers work as they do everywhere.
     Where the browser can style the picker (appearance: base-select), the styles below give it the app's look. -->
{#snippet dropdown()}
    <select
        class="select as-{variant}"
        class:grow
        class:dotted={chosenColor !== undefined && variant !== "chip"}
        {value}
        aria-label={label ?? caption}
        onchange={choose}
    >
        {#each options as option (option.value)}
            <option value={option.value}>{option.label}</option>
        {/each}
    </select>
{/snippet}

{#snippet dot()}
    {#if chosenColor !== undefined}
        <i class="dot" style:background="var(--c{chosenColor})" aria-hidden="true"></i>
    {/if}
{/snippet}

{#if variant === "chip"}
    <label class="chip" class:active>
        {@render dot()}
        {#if caption}
            <span class="caption">{caption}</span>
        {/if}
        {@render dropdown()}
    </label>
{:else if chosenColor !== undefined}
    <span class="with-dot" class:grow>
        {@render dot()}
        {@render dropdown()}
    </span>
{:else}
    {@render dropdown()}
{/if}

<style>
    .select {
        color: var(--text);
        font: inherit;
        cursor: pointer;
    }

    /* A field matches the text inputs of a form. */
    .as-field {
        width: 100%;
        white-space: nowrap;
        padding: 0.5rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
    }

    /* A compact dropdown is a field for a toolbar row: smaller, and only as wide as its text. */
    .as-compact {
        padding: 0.3125rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        font-size: var(--text-sm);
    }

    .grow {
        flex: 1 1 8rem;
        min-width: 0;
    }

    /* The color of the chosen option, such as a project, drawn over the start of the dropdown. */
    .with-dot {
        position: relative;
        display: block;
    }

    .dot {
        flex: none;
        width: 0.625rem;
        height: 0.625rem;
        border-radius: 50%;
    }

    .with-dot > .dot {
        position: absolute;
        top: 50%;
        left: 0.625rem;
        translate: 0 -50%;
        pointer-events: none;
    }

    .with-dot > .dotted {
        padding-left: 1.75rem;
    }

    .as-field:focus-visible,
    .as-compact:focus-visible {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    /* A chip is a pill in a toolbar, with the name of the filter in front. The select inside has no look of its own. */
    .chip {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .chip.active {
        border-color: var(--accent);
        color: var(--accent);
    }

    .chip:has(:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }

    .as-chip {
        max-width: 14rem;
        padding: 0;
        border: 0;
        background: transparent;
        font-size: var(--text-xs);
        font-weight: 600;
    }

    .as-chip:focus-visible {
        outline: none;
    }

    /*
     * The customizable select: the browser lets the button and the picker be styled like any
     * element. Browsers without it keep their own picker and the styles above.
     */
    @supports (appearance: base-select) {
        .select,
        .select::picker(select) {
            appearance: base-select;
        }

        .select {
            display: inline-flex;
            align-items: center;
            justify-content: space-between;
            gap: 0.5rem;
            text-align: left;
        }

        .as-chip,
        .as-compact {
            field-sizing: content;
        }

        .select::picker-icon {
            flex: none;
            width: 1rem;
            height: 1rem;
            background: var(--text-muted);
            mask: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E") center / contain no-repeat;
            content: "";
            transition: rotate var(--motion);
        }

        .select:open::picker-icon {
            rotate: 180deg;
        }

        .select::picker(select) {
            min-width: max(anchor-size(width), 9rem);
            max-height: min(20rem, 60dvh);
            margin-block: 0.25rem;
            padding: 0.25rem;
            border: 1px solid var(--border);
            border-radius: var(--radius);
            background: var(--surface);
            color: var(--text);
            font-size: var(--text-md);
            opacity: 0;
            transition:
                opacity var(--slide),
                translate var(--slide),
                display var(--slide) allow-discrete,
                overlay var(--slide) allow-discrete;
            translate: 0 -4px;
        }

        .select:open::picker(select) {
            opacity: 1;
            translate: 0 0;
        }

        @starting-style {
            .select:open::picker(select) {
                opacity: 0;
                translate: 0 -4px;
            }
        }

        .select option {
            display: flex;
            align-items: center;
            gap: 0.75rem;
            padding: 0.4375rem 0.625rem;
            border-radius: 6px;
            font-size: var(--text-md);
            font-weight: 400;
        }

        .select option:hover,
        .select option:focus-visible {
            background: color-mix(in srgb, var(--accent) 10%, transparent);
            outline: none;
        }

        .select option:checked {
            color: var(--accent);
            font-weight: 600;
        }

        .select option::checkmark {
            order: 1;
            margin-left: auto;
            color: var(--accent);
        }

        @media (pointer: coarse) {
            .select option {
                min-height: 2.5rem;
            }
        }
    }
</style>
