<script lang="ts">
    /** The Odyssey mark: a ring cut by a path. It takes the text color of its parent. */
    let { size = 24 }: { size?: number } = $props();

    /** Makes the cut's mask id unique, since a page can hold several logos. */
    const id = $props.id();

    /** The path is thicker at small sizes, where 3 units would render about 1px wide. */
    const path = $derived(size < 32 ? 4.5 : 3);
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
    <mask id="{id}-cut">
        <rect width="64" height="64" fill="white" />
        <path d="M10 54L54 10" stroke="black" stroke-width={path * 2} stroke-linecap="round" />
    </mask>
    <circle
        cx="32"
        cy="32"
        r="23"
        fill="none"
        stroke="currentColor"
        stroke-width="9"
        mask="url(#{id}-cut)"
    />
    <path d="M18 46L46 18" stroke="currentColor" stroke-width={path} stroke-linecap="round" />
</svg>
