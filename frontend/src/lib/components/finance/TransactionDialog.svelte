<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { onMount } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { todayDate } from "#lib/finance/dates.ts";
    import { emptyFields, fieldsFromTransaction } from "#lib/finance/tx-form.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { backdrop, dialog as dialogMotion } from "#lib/motion.ts";
    import TransactionForm from "./TransactionForm.svelte";
    import IconButton from "../IconButton.svelte";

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

    let dialog = $state<HTMLDialogElement>();
    let tx = $state<Transaction>();
    let loadMessage = $state<string | null>(null);

    const isReady = $derived(id === undefined || tx !== undefined);

    onMount(() => {
        dialog?.showModal();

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

<!-- The native backdrop cannot be animated, so this dim layer fades instead and the native one is clear. -->
<div class="scrim" in:backdrop out:backdrop></div>

<!-- Esc is the dialog's own cancel event. A click on the backdrop lands on the dialog itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
    bind:this={dialog}
    aria-label={id === undefined ? "Add transaction" : "Edit transaction"}
    in:dialogMotion
    out:dialogMotion
    oncancel={(event) => {
        event.preventDefault();
        onclose();
    }}
    onclick={(event) => {
        if (event.target === dialog) {
            onclose();
        }
    }}
>
    {#if loadMessage}
        <div class="state">
            <p class="form-error" role="alert">{loadMessage}</p>
            <IconButton icon={X} label="Close" onclick={onclose} />
        </div>
    {:else if !isReady}
        <p class="state muted">Loading…</p>
    {:else}
        <TransactionForm
            initial={tx ? fieldsFromTransaction(tx) : newFields()}
            {tx}
            {onclose}
            {ondone}
            {ondelete}
        />
    {/if}
</dialog>

<style>
    dialog {
        width: min(35rem, calc(100% - 2rem));
        max-height: calc(100dvh - 2rem);
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
    }

    .scrim {
        position: fixed;
        inset: 0;
        z-index: 30;
        background: color-mix(in srgb, var(--bg) 70%, transparent);
    }

    dialog::backdrop {
        background: transparent;
    }

    .state {
        margin: 0;
        padding: 1.25rem;
    }

    .muted {
        color: var(--text-muted);
    }

    @media (max-width: 48rem) {
        dialog {
            width: 100%;
            max-width: none;
            height: 100dvh;
            max-height: none;
            border: 0;
            border-radius: 0;
        }

        dialog :global(.form) {
            height: 100dvh;
            max-height: none;
        }

        dialog :global(.body) {
            flex: 1;
        }
    }
</style>
