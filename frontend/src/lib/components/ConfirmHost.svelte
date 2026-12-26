<script lang="ts">
    import { AlertDialog } from "bits-ui";
    import { confirmation } from "#lib/confirm/current.ts";
</script>

<AlertDialog.Root open={confirmation.question !== null} onOpenChange={(open) => !open && confirmation.answer(false)}>
    <AlertDialog.Portal>
        <AlertDialog.Overlay class="scrim" />
        <AlertDialog.Content class="modal confirm" style="--w: min(100% - 2rem, 24rem)">
            <AlertDialog.Title class="confirm-title">Are you sure?</AlertDialog.Title>
            <AlertDialog.Description class="confirm-text">{confirmation.question}</AlertDialog.Description>
            <div class="confirm-actions">
                <AlertDialog.Cancel class="button button-quiet">Cancel</AlertDialog.Cancel>
                <AlertDialog.Action class="button button-danger" onclick={() => confirmation.answer(true)}>Delete</AlertDialog.Action>
            </div>
        </AlertDialog.Content>
    </AlertDialog.Portal>
</AlertDialog.Root>

<style>
    :global(.modal.confirm) {
        z-index: 85;
        padding: 1.25rem;
    }

    :global(.confirm-title) {
        margin: 0 0 0.5rem;
        font-family: var(--font-display);
        font-size: var(--text-base);
    }

    :global(.confirm-text) {
        margin: 0 0 1rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.confirm-actions) {
        display: flex;
        justify-content: flex-end;
        gap: 0.5rem;
    }
</style>
