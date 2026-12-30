<script lang="ts">
    /**
     * Placeholder rows in the shape of a list while its data loads. It stays blank for the first
     * 300ms, so a fast load does not flash.
     */
    let { rows = 4, label = "Loading" }: { rows?: number; label?: string } = $props();
</script>

<div class="skeleton" role="status" aria-label={label}>
    {#each { length: rows }, index (index)}
        <span class="row">
            <span class="dot"></span>
            <span class="line" style:width="{55 + ((index * 23) % 40)}%"></span>
        </span>
    {/each}
</div>

<style>
    .skeleton {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        padding-block: var(--space-2);
        animation: skeleton-show 1ms 300ms both;
    }

    .row {
        display: flex;
        align-items: center;
        gap: var(--space-3);
    }

    .dot,
    .line {
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }

    .dot {
        flex: none;
        width: 1.125rem;
        height: 1.125rem;
        border-radius: 50%;
    }

    .line {
        height: 0.75rem;
        border-radius: 999px;
    }

    /* Only the delay matters, so reduced motion, which shortens durations, keeps it. */
    @keyframes skeleton-show {
        from {
            opacity: 0;
        }
    }
</style>
