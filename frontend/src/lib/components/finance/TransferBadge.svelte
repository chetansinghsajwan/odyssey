<script lang="ts">
    import ArrowLeftRight from "@lucide/svelte/icons/arrow-left-right";

    let { size = 32 }: { size?: number } = $props();
</script>

<span class="badge" style:width="{size}px" style:height="{size}px" aria-hidden="true">
    <ArrowLeftRight size={Math.round(size / 2)} />
</span>

<style>
    .badge {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        border-radius: var(--radius);
        background: color-mix(in srgb, var(--text-muted) 16%, transparent);
        color: var(--text-muted);
    }
</style>
