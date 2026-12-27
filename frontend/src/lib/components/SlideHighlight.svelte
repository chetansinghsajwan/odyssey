<script lang="ts">
    let { selector }: { selector: string } = $props();

    let self = $state<HTMLSpanElement>();

    /** Where the highlight sits. When nothing is chosen it keeps its place and fades out. */
    let box = $state({ left: 0, top: 0, width: 0, height: 0, visible: false });

    /** True once the highlight has its first position, so it slides only after that. */
    let placed = $state(false);

    // The highlight sits under whichever sibling matches the selector. It follows the match when
    // the match changes or its parent resizes.
    $effect(() => {
        const parent = self?.parentElement;

        if (!parent) {
            return;
        }

        function place() {
            const chosen = parent?.querySelector<HTMLElement>(selector);

            box = chosen
                ? {
                      left: chosen.offsetLeft,
                      top: chosen.offsetTop,
                      width: chosen.offsetWidth,
                      height: chosen.offsetHeight,
                      visible: true,
                  }
                : { ...box, visible: false };
        }

        place();

        const resized = new ResizeObserver(place);
        resized.observe(parent);

        const changed = new MutationObserver(place);
        changed.observe(parent, {
            subtree: true,
            childList: true,
            attributes: true,
            attributeFilter: ["class", "aria-current", "data-state"],
        });

        const frame = requestAnimationFrame(() => (placed = true));

        return () => {
            resized.disconnect();
            changed.disconnect();
            cancelAnimationFrame(frame);
        };
    });
</script>

<span
    class="highlight"
    class:slides={placed}
    bind:this={self}
    style:left="{box.left}px"
    style:top="{box.top}px"
    style:width="{box.width}px"
    style:height="{box.height}px"
    style:opacity={box.visible ? 1 : 0}
    aria-hidden="true"
></span>

<style>
    /* The parent sets the colour and corner with --highlight and --highlight-radius, and is positioned. */
    .highlight {
        position: absolute;
        z-index: 0;
        border-radius: var(--highlight-radius, 6px);
        background: var(--highlight);
        pointer-events: none;
    }

    .highlight.slides {
        transition:
            left var(--glide),
            top var(--glide),
            width var(--glide),
            height var(--glide),
            opacity var(--motion);
    }
</style>
