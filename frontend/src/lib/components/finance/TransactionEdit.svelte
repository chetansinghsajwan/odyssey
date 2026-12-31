<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import X from "@lucide/svelte/icons/x";
    import { onMount } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { todayDate } from "@odyssey/mochi/dates.ts";
    import { emptyFields, fieldsFromTransaction } from "#lib/finance/tx-form.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import TransactionForm from "./TransactionForm.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";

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

<!-- The form side of the transaction dialog: it reads the transaction first when editing one. -->
{#if loadMessage}
    <div class="state">
        <p class="form-error" role="alert">{loadMessage}</p>
        <Button icon={X} label="Close" onclick={onclose} />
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

<style>
    .state {
        margin: 0;
        padding: var(--space-4);
    }
</style>
