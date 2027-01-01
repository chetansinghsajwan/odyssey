<script lang="ts">
    /** A tag as a small outlined pill, in the color the user picked or the default tag color. */
    let { name, color }: { name: string; color?: string } = $props();
</script>

<span class="chip" style:--tag-color={color}>{name}</span>

<style>
    .chip {
        padding: 0 var(--space-2);
        border: 1px solid var(--tag-color, var(--tag));
        border-radius: 999px;
        color: var(--tag-color, var(--tag));
        font-size: var(--text-sm);
        white-space: nowrap;
    }
</style>
