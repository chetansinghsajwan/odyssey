<script lang="ts">
    import { categoryColor } from "#lib/finance/category-color.ts";

    let {
        value,
        label = "Color",
        onchange,
    }: { value: number; label?: string; onchange: (colorIndex: number) => void } = $props();

    const indexes = [1, 2, 3, 4, 5, 6];
</script>

<div class="picker" role="radiogroup" aria-label={label}>
    {#each indexes as index (index)}
        <button
            class="swatch"
            type="button"
            role="radio"
            aria-checked={index === value}
            aria-label="Color {index}"
            style:background={categoryColor(index)}
            onclick={() => onchange(index)}
        ></button>
    {/each}
</div>

<style>
    .picker {
        display: flex;
        gap: var(--space-1);
    }

    .swatch {
        width: 1.5rem;
        height: 1.5rem;
        padding: 0;
        border: 2px solid var(--surface);
        border-radius: 999px;
        cursor: pointer;
    }

    .swatch[aria-checked="true"] {
        outline: 2px solid var(--text);
        outline-offset: 1px;
    }

    .swatch:focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 3px;
    }
</style>
