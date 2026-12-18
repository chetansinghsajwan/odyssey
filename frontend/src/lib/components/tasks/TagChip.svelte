<script lang="ts">
    /** A tag as a small outlined pill, in the color the user picked or the default tag color. */
    let { name, color }: { name: string; color?: string } = $props();
</script>

<span class="chip" style:--tag-color={color}>{name}</span>

<style>
    .chip {
        padding: 0 0.5rem;
        border: 1px solid var(--tag-color, var(--purple));
        border-radius: 999px;
        color: var(--tag-color, var(--purple));
        font-size: var(--text-xs);
        white-space: nowrap;
    }
</style>
