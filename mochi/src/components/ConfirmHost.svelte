<script lang="ts">
    import Button from "./Button.svelte";
    import { AlertDialog } from "bits-ui";
    import { confirmation } from "../confirm/current.ts";
</script>

<AlertDialog.Root open={confirmation.question !== null} onOpenChange={(open) => !open && confirmation.answer(false)}>
    <AlertDialog.Portal>
        <AlertDialog.Overlay class="scrim" />
        <AlertDialog.Content class="modal confirm" style="--w: min(100% - 2rem, 24rem)">
            <AlertDialog.Title class="confirm-title">Are you sure?</AlertDialog.Title>
            <AlertDialog.Description class="confirm-text">{confirmation.question}</AlertDialog.Description>
            <div class="confirm-actions">
                <AlertDialog.Cancel>
                    {#snippet child({ props })}<Button {...props} kind="quiet">Cancel</Button>{/snippet}
                </AlertDialog.Cancel>
                <AlertDialog.Action onclick={() => confirmation.answer(true)}>
                    {#snippet child({ props })}<Button {...props} kind="danger">Delete</Button>{/snippet}
                </AlertDialog.Action>
            </div>
        </AlertDialog.Content>
    </AlertDialog.Portal>
</AlertDialog.Root>

<style>
    :global(.modal.confirm) {
        z-index: 85;
        padding: var(--space-4);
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
