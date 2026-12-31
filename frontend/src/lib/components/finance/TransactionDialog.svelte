<script lang="ts">
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";
    import type { TxOpenState } from "#lib/finance/tx-query.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import TransactionEdit from "./TransactionEdit.svelte";
    import TransactionView from "./TransactionView.svelte";

    let {
        open,
        onedit,
        ondismiss,
        onclose,
        ondone,
        ondelete,
    }: {
        /** What is open: a transaction to view or edit, or a new one. */
        open: Exclude<TxOpenState, { mode: "none" }>;
        /** Moves from the view to the edit form. */
        onedit: () => void;
        /** Closes the view, or a press outside it. */
        ondismiss: () => void;
        /** Closes the form: an edit goes back to the view, and a new one just closes. */
        onclose: () => void;
        ondone: (tx: Transaction, notice: string | null) => void;
        ondelete: () => void;
    } = $props();

    const id = $derived(open.mode === "new" ? undefined : open.id);
    const label = $derived(
        open.mode === "view" ? "Transaction" : open.mode === "edit" ? "Edit transaction" : "Add transaction",
    );
</script>

<!-- One dialog for viewing, editing and adding, so moving between them swaps the content in place.
     Only the view closes on a press outside: the form asks first through its own close button. -->
<Dialog
    onclose={open.mode === "view" ? ondismiss : onclose}
    {label}
    width="min(100% - 3rem, 35rem)"
    height="min(100% - 3rem, 46rem)"
    sheet
    dismissOnOutside={open.mode === "view"}
    handlesEscape={false}
>
    {#key `${id}:${open.mode}`}
        {#if open.mode === "view"}
            <TransactionView id={open.id} {onedit} onclose={ondismiss} />
        {:else}
            <TransactionEdit {id} {onclose} {ondone} {ondelete} />
        {/if}
    {/key}
</Dialog>
