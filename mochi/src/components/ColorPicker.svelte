<script lang="ts">
    import { RadioGroup } from "bits-ui";

    let {
        value,
        label = "Color",
        onchange,
    }: { value: number; label?: string; onchange: (colorIndex: number) => void } = $props();

    /** The color numbers of the palette, drawn from the --c1 to --c6 theme tokens. */
    const indexes = [1, 2, 3, 4, 5, 6];
</script>

<!-- A radio group: one tab stop, and the arrow keys move between the colors. -->
<RadioGroup.Root
    class="color-picker"
    orientation="horizontal"
    aria-label={label}
    value={String(value)}
    onValueChange={(next) => onchange(Number(next))}
>
    {#each indexes as index (index)}
        <RadioGroup.Item class="color-swatch" value={String(index)} aria-label="Color {index}" style="background: var(--c{index})" />
    {/each}
</RadioGroup.Root>

<style>
    /* Global, since bits-ui renders the elements and Svelte cannot scope a class passed to it. */
    :global(.color-picker) {
        display: flex;
        gap: var(--space-1);
    }

    :global(.color-swatch) {
        width: 1.5rem;
        height: 1.5rem;
        padding: 0;
        border: 2px solid var(--surface);
        border-radius: 999px;
        cursor: pointer;
    }

    :global(.color-swatch[data-state="checked"]) {
        outline: 2px solid var(--text);
        outline-offset: 1px;
    }

    :global(.color-swatch:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 3px;
    }
</style>
