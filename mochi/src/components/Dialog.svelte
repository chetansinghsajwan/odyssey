<script lang="ts" module>
    /** The dialog that opened in this frame, or null. It tells a swap of two dialogs from a close. */
    let justOpened: HTMLElement | null = null;

    /** Plays the closing animation on a dialog the owner has already removed, then drops it. */
    function playClosing(node: HTMLElement, scrolled: Map<Element, number>): void {
        // The owner removes the dialog in this same task, so it goes back in right after, before a paint.
        queueMicrotask(() => {
            if (justOpened) {
                // Another dialog took this one's place, so it stands there at once instead of sliding up.
                for (const animation of justOpened.getAnimations()) animation.finish();

                return;
            }

            node.inert = true;
            node.classList.add("closing");
            document.body.append(node);
            for (const [element, top] of scrolled) element.scrollTop = top;
            void Promise.allSettled(node.getAnimations().map((animation) => animation.finished)).then(() => node.remove());
        });
    }
</script>

<script lang="ts">
    import { Dialog } from "bits-ui";
    import type { Snippet } from "svelte";
    import { provideSheetClose } from "../sheet-drag.ts";

    let {
        onclose,
        label,
        labelledby,
        width = "min(100% - 2rem, 32rem)",
        height,
        top = false,
        sheet = false,
        dismissOnOutside = false,
        handlesEscape = true,
        children,
    }: {
        /** Called when Escape or a press outside asks to close. The owner decides whether it closes. */
        onclose: () => void;
        /** The name a screen reader announces. Use `labelledby` when a heading in the dialog says it. */
        label?: string;
        labelledby?: string;
        /** Any CSS width and height. Without a height the dialog is as tall as its content. */
        width?: string;
        height?: string;
        /** Sits near the top of the window instead of the middle, for forms that grow. */
        top?: boolean;
        /** Fills most of the screen on a phone, as a bottom sheet. */
        sheet?: boolean;
        /** A press on the dim layer closes the dialog. */
        dismissOnOutside?: boolean;
        /** Escape closes it. Off where the page already handles Escape itself. */
        handlesEscape?: boolean;
        children: Snippet;
    } = $props();

    // A drag down on the sheet's header asks to close, the same as Escape.
    provideSheetClose(() => onclose());

    let content = $state<HTMLElement | null>(null);

    $effect(() => {
        const node = content;
        if (!node) return;

        // Removing the dialog resets its scroll positions, so they are noted as they change.
        const scrolled = new Map<Element, number>();
        node.addEventListener(
            "scroll",
            ({ target }) => {
                if (target instanceof Element) scrolled.set(target, target.scrollTop);
            },
            { capture: true, passive: true },
        );

        justOpened = node;
        requestAnimationFrame(() => {
            if (justOpened === node) justOpened = null;
        });

        return () => {
            if (justOpened === node) justOpened = null;
            playClosing(node, scrolled);
        };
    });
</script>

<Dialog.Root open onOpenChange={(next) => !next && onclose()}>
    <Dialog.Portal>
        <Dialog.Overlay class="scrim" />
        <Dialog.Content
            bind:ref={content}
            class="dialog {top ? 'top' : ''} {sheet ? 'sheet' : ''}"
            style="--w: {width};{height ? ` --h: ${height};` : ''}"
            aria-label={label}
            aria-labelledby={labelledby}
            escapeKeydownBehavior={handlesEscape ? "close" : "ignore"}
            interactOutsideBehavior={dismissOnOutside ? "close" : "ignore"}
        >
            {@render children()}
        </Dialog.Content>
    </Dialog.Portal>
</Dialog.Root>

<style>
    /* On a phone every dialog is a bottom sheet that slides up. A sheet is the tall one. */
    :global(.dialog) {
        position: fixed;
        inset: auto 0 0 0;
        z-index: 31;
        width: 100%;
        height: var(--h, fit-content);
        max-height: calc(100dvh - 2rem);
        margin: 0;
        overflow: hidden;
        border: 0;
        border-radius: var(--radius-sheet) var(--radius-sheet) 0 0;
        background: var(--surface);
        box-shadow: var(--shadow-dialog);
        color: var(--text);
        outline: none;
        animation: sheet-in var(--sheet);
    }

    :global(.dialog.top) {
        display: flex;
        flex-direction: column;
    }

    :global(.dialog.sheet) {
        height: calc(100dvh - 2rem);
    }

    :global(.dialog.closing),
    :global(.dialog[data-state="closed"]) {
        animation: sheet-out var(--sheet) forwards;
    }

    /* On a wide screen a dialog is centered, without a transform, so the open animation owns the transform. */
    @media (min-width: 48rem) {
        :global(.dialog) {
            inset: 0;
            width: var(--w);
            margin: auto;
            border-radius: var(--radius-dialog);
            animation: modal-in var(--slide);
        }

        :global(.dialog.top) {
            bottom: auto;
            margin-top: var(--space-12);
            max-height: calc(100dvh - 3.75rem);
        }

        :global(.dialog.sheet) {
            height: var(--h, fit-content);
        }

        :global(.dialog[data-state="closed"]) {
            animation: modal-in var(--slide);
        }

        /* A wide screen has no closing animation, so the dialog is gone at once. */
        :global(.dialog.closing) {
            animation: none;
        }
    }

    @keyframes modal-in {
        from {
            opacity: 0;
            scale: 0.97;
        }
    }

    @keyframes sheet-in {
        from {
            translate: 0 100%;
        }
    }

    @keyframes sheet-out {
        to {
            translate: 0 100%;
        }
    }
</style>
