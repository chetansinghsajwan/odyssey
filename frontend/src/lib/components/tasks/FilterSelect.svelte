<script lang="ts" generics="Value extends string">
    import ChevronDown from "@lucide/svelte/icons/chevron-down";

    let {
        label,
        value = $bindable(),
        options,
    }: { label: string; value: Value; options: { value: Value; label: string }[] } = $props();

    const isActive = $derived(options[0]?.value !== value);
</script>

<!-- A chip that is a native select: it gets the keyboard and the phone pickers for free. -->
<label class="chip" class:active={isActive}>
    <span>{label}</span>
    <select bind:value aria-label={label}>
        {#each options as option (option.value)}
            <option value={option.value}>{option.label}</option>
        {/each}
    </select>
    <ChevronDown size={13} aria-hidden="true" />
</label>

<style>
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

    select {
        appearance: none;
        max-width: 9rem;
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-xs);
        font-weight: 600;
        cursor: pointer;
    }

    select:focus-visible {
        outline: none;
    }

    .chip:has(select:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }

    @media (pointer: coarse) {
        .chip {
            min-height: 2.25rem;
        }
    }

    option {
        background: var(--surface);
        color: var(--text);
    }
</style>
