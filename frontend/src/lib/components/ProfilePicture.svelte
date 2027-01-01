<script lang="ts">
    let { name, url, size = 32 }: { name: string; url: string | null; size?: number } = $props();

    /** The first letters of the first two words of the name, such as "AL" for Ada Lovelace. */
    const initials = $derived(
        name
            .split(/\s+/)
            .filter(Boolean)
            .slice(0, 2)
            .map((word) => word[0].toUpperCase())
            .join(""),
    );
</script>

<!-- A round profile picture, or the name's initials when there is no picture. The name beside it
     says who it is, so the picture is hidden from screen readers. -->
<span class="picture" style:width="{size}px" style:height="{size}px" style:font-size="{Math.round(size * 0.4)}px" aria-hidden="true">
    {#if url}
        <img src={url} alt="" />
    {:else}
        {initials}
    {/if}
</span>

<style>
    .picture {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        overflow: hidden;
        border-radius: 50%;
        background: color-mix(in srgb, var(--accent) 16%, var(--surface));
        color: color-mix(in srgb, var(--accent) 75%, var(--text));
        font-weight: 600;
        user-select: none;
    }

    img {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }
</style>
