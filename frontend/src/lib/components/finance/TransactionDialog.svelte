<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import X from "@lucide/svelte/icons/x";
    import { onMount } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { todayDate } from "@odyssey/mochi/dates.ts";
    import { emptyFields, fieldsFromTransaction } from "#lib/finance/tx-form.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import TransactionForm from "./TransactionForm.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";
    import Modal from "@odyssey/mochi/components/Modal.svelte";

    let {
        id,
        onclose,
        ondone,
        ondelete,
    }: {
        /** The transaction to edit, or undefined to create one. */
        id?: string;
        onclose: () => void;
        ondone: (tx: Transaction, notice: string | null) => void;
        ondelete: () => void;
    } = $props();

    let tx = $state<Transaction>();
    let loadMessage = $state<string | null>(null);

    const isReady = $derived(id === undefined || tx !== undefined);

    onMount(() => {
        if (id === undefined) {
            return;
        }

        void finance.fetchTransaction(id).then((answer) => {
            if (answer.ok) {
                tx = answer.data;
            } else {
                loadMessage = answer.message;
            }
        });
    });

    /** The fields a new transaction starts with: today, in the account used last. */
    function newFields() {
        return emptyFields(todayDate(), finance.lastAccountId || finance.accounts[0]?.id || "");
    }
</script>

<Modal onclose={onclose} label={id === undefined ? "Add transaction" : "Edit transaction"} width="min(35rem, calc(100% - 2rem))" sheet dismissOnOutside>
    {#if loadMessage}
        <div class="state">
            <p class="form-error" role="alert">{loadMessage}</p>
            <IconButton icon={X} label="Close" onclick={onclose} />
        </div>
    {:else if !isReady}
        <div class="state"><Skeleton rows={3} /></div>
    {:else}
        <TransactionForm
            initial={tx ? fieldsFromTransaction(tx) : newFields()}
            {tx}
            {onclose}
            {ondone}
            {ondelete}
        />
    {/if}
</Modal>

<style>
    .state {
        margin: 0;
        padding: var(--space-4);
    }

    /* On a phone the form fills the sheet. */
    :global(.modal) :global(.form) {
        height: 100%;
        max-height: none;
    }

    :global(.modal) :global(.body) {
        flex: 1;
    }

    @media (min-width: 48rem) {
        :global(.modal) :global(.form) {
            height: auto;
            max-height: calc(100dvh - 2rem);
        }
    }
</style>
