<script lang="ts">
    import { Dialog } from "bits-ui";
    import type { Snippet } from "svelte";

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
</script>

<Dialog.Root open onOpenChange={(next) => !next && onclose()}>
    <Dialog.Portal>
        <Dialog.Overlay class="scrim" />
        <Dialog.Content
            class="modal {top ? 'top' : ''} {sheet ? 'sheet' : ''}"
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
    /* Centered without a transform, so the open animation owns the transform. */
    :global(.modal) {
        position: fixed;
        inset: 0;
        z-index: 31;
        width: var(--w);
        height: var(--h, fit-content);
        max-height: calc(100dvh - 2rem);
        margin: auto;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
        outline: none;
        animation: modal-in var(--slide);
    }

    :global(.modal.top) {
        bottom: auto;
        margin-top: 2.75rem;
        max-height: calc(100dvh - 3.75rem);
        overflow-y: auto;
    }

    @keyframes modal-in {
        from {
            opacity: 0;
            scale: 0.97;
        }
    }

    /* On a phone every dialog is a bottom sheet that slides up. A sheet is the tall one. */
    @keyframes sheet-in {
        from {
            translate: 0 100%;
        }
    }

    @media (max-width: 48rem) {
        :global(.modal),
        :global(.modal.top) {
            inset: auto 0 0 0;
            width: 100%;
            margin: 0;
            max-height: calc(100dvh - 2rem);
            border-width: 1px 0 0;
            border-radius: var(--radius-large) var(--radius-large) 0 0;
            animation: sheet-in var(--glide);
        }

        :global(.modal.top) {
            overflow-y: auto;
        }

        :global(.modal.sheet) {
            height: calc(100dvh - 2rem);
        }
    }
</style>
