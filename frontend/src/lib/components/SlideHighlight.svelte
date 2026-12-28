<script lang="ts">
    import { untrack } from "svelte";

    let { selector, wobble = false }: { selector: string; wobble?: boolean } = $props();

    let self = $state<HTMLSpanElement>();

    /** Where the highlight sits. When nothing is chosen it keeps its place and fades out. */
    let box = $state({ left: 0, top: 0, width: 0, height: 0, right: 0, visible: false });

    /** Which way the highlight last moved, so a wobbling one knows which edge leads. */
    let heading = $state<"forward" | "back">("forward");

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

            if (chosen) {
                // Untracked, so reading the old place does not make this effect depend on it.
                const before = untrack(() => box.left);

                if (chosen.offsetLeft !== before) {
                    heading = chosen.offsetLeft > before ? "forward" : "back";
                }

                box = {
                    left: chosen.offsetLeft,
                    top: chosen.offsetTop,
                    width: chosen.offsetWidth,
                    height: chosen.offsetHeight,
                    right: (parent?.clientWidth ?? 0) - chosen.offsetLeft - chosen.offsetWidth,
                    visible: true,
                };
            } else {
                box = { ...untrack(() => box), visible: false };
            }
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
    class:wobble
    data-heading={heading}
    bind:this={self}
    style:left="{box.left}px"
    style:top="{box.top}px"
    style:width={wobble ? undefined : `${box.width}px`}
    style:right={wobble ? `${box.right}px` : undefined}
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

    /* A wobbling highlight stretches like a tail: the edge it moves towards goes straight to its
       place and the edge behind lags and catches up. */
    .highlight.wobble.slides[data-heading="forward"] {
        transition-property: left, right, top, height, opacity;
        transition-duration: 230ms, 130ms, 180ms, 180ms, 100ms;
        transition-timing-function:
            cubic-bezier(0.25, 0.5, 0.4, 1), cubic-bezier(0.25, 0.5, 0.4, 1), ease-out, ease-out,
            ease-out;
    }

    .highlight.wobble.slides[data-heading="back"] {
        transition-property: left, right, top, height, opacity;
        transition-duration: 130ms, 230ms, 180ms, 180ms, 100ms;
        transition-timing-function:
            cubic-bezier(0.25, 0.5, 0.4, 1), cubic-bezier(0.25, 0.5, 0.4, 1), ease-out, ease-out,
            ease-out;
    }
</style>
