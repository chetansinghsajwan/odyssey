<script lang="ts">
    import Button from "./Button.svelte";
    import { AlertDialog } from "bits-ui";
    import { confirmation } from "../confirm/current.ts";
</script>

<AlertDialog.Root open={confirmation.question !== null} onOpenChange={(open) => !open && confirmation.answer(false)}>
    <AlertDialog.Portal>
        <AlertDialog.Overlay class="scrim" />
        <AlertDialog.Content class="confirm">
            <AlertDialog.Title class="confirm-title">Are you sure?</AlertDialog.Title>
            <AlertDialog.Description class="confirm-text">{confirmation.question}</AlertDialog.Description>
            <div class="confirm-actions">
                <AlertDialog.Cancel>
                    {#snippet child({ props })}<Button {...props} kind="quiet">Cancel</Button>{/snippet}
                </AlertDialog.Cancel>
                <AlertDialog.Action onclick={() => confirmation.answer(true)}>
                    {#snippet child({ props })}<Button {...props} kind="danger">{confirmation.action}</Button>{/snippet}
                </AlertDialog.Action>
            </div>
        </AlertDialog.Content>
    </AlertDialog.Portal>
</AlertDialog.Root>

<style>
    /*
     * A card that floats just above the bottom edge on a phone and a small centered box on a wide
     * screen, above every other popup.
     */
    :global(.confirm) {
        position: fixed;
        inset: auto var(--space-3) max(var(--space-3), env(safe-area-inset-bottom));
        z-index: 85;
        margin: 0;
        padding: calc(var(--space-4) + var(--space-1));
        border: 0;
        border-radius: var(--radius-sheet);
        background: var(--surface);
        box-shadow: var(--shadow-dialog);
        color: var(--text);
        outline: none;
        animation: sheet-in var(--sheet);
    }

    :global(.confirm[data-state="closed"]) {
        animation: sheet-out var(--sheet) forwards;
    }

    @media (min-width: 48rem) {
        :global(.confirm) {
            inset: 0;
            width: min(100% - 2rem, 24rem);
            height: fit-content;
            margin: auto;
            padding: var(--space-4);
            border-radius: var(--radius-dialog);
            animation: confirm-in var(--slide);
        }

        :global(.confirm[data-state="closed"]) {
            animation: none;
        }
    }

    @keyframes confirm-in {
        from {
            opacity: 0;
            scale: 0.97;
        }
    }

    /* The card starts below the screen, past the gap under it too. */
    @keyframes sheet-in {
        from {
            translate: 0 calc(100% + var(--space-12));
        }
    }

    @keyframes sheet-out {
        to {
            translate: 0 calc(100% + var(--space-12));
        }
    }

    :global(.confirm-title) {
        margin: 0 0 var(--space-2);
        font-family: var(--font-display);
        font-size: var(--text-md);
    }

    :global(.confirm-text) {
        margin: 0 0 var(--space-4);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.confirm-actions) {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-2);
    }
</style>
