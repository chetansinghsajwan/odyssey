<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import X from "@lucide/svelte/icons/x";
    import { untrack } from "svelte";
    import { page } from "$app/state";
    import FinanceHeader from "#lib/components/finance/FinanceHeader.svelte";
    import TransactionDialog from "#lib/components/finance/TransactionDialog.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { leave, period } from "@odyssey/mochi/motion.ts";
    import { transactionSelection } from "#lib/selection/current.ts";
    import { showTransaction } from "#lib/finance/navigate.ts";
    import { parseTxQuery, type TxOpenState } from "#lib/finance/tx-query.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { session } from "#lib/session/current.ts";
    import { isTypingTarget } from "#lib/tasks/keys.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    const open = $derived(parseTxQuery(page.url.searchParams));
    const isTransactionsPage = $derived(page.url.pathname.replace(/\/$/, "") === "/finance/transactions");

    // Load the finance data once someone is signed in. Signing out forgets it, in the root layout.
    $effect(() => {
        if (session.status === "signed-in" && untrack(() => finance.state) === "idle") {
            void finance.load();
        }
    });

    /** Moves to another open state by changing the page address. */
    function show(state: TxOpenState, replace = false) {
        void showTransaction(state, replace);
    }

    /** Closes the form: an edit goes back to the transaction's view, and a new one just closes. */
    function closeDialog() {
        show(open.mode === "edit" ? { mode: "view", id: open.id } : { mode: "none" }, true);
    }

    /** After a save: an edit on the transactions page goes back to its view, and anything else closes. */
    function onSaved(tx: Transaction, notice: string | null) {
        finance.notice = notice;
        show(isTransactionsPage && open.mode === "edit" ? { mode: "view", id: tx.id } : { mode: "none" }, true);
    }

    /** N opens a new transaction when not typing, and Esc closes the view. */
    function onkeydown(event: KeyboardEvent) {
        if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) {
            return;
        }

        if (event.key === "Escape" && transactionSelection.size > 0) {
            transactionSelection.clear();

            return;
        }

        if (event.key === "n" && open.mode === "none" && !isTypingTarget(event.target)) {
            event.preventDefault();
            show({ mode: "new" });

            return;
        }

        if (event.key === "Escape" && open.mode === "view") {
            show({ mode: "none" }, true);
        }
    }
</script>

<svelte:window {onkeydown} />

<svelte:head>
    <title>Money</title>
</svelte:head>

<div class="finance">
    <FinanceHeader />

    {#if finance.notice}
        <p class="notice" role="status">
            <span>{finance.notice}</span>
            <Button icon={X} label="Dismiss" small onclick={() => (finance.notice = null)} />
        </p>
    {/if}

    {#if finance.state === "failed"}
        <LoadError message={finance.message} retry={() => finance.load()} />
    {:else if finance.state !== "ready"}
        <Skeleton />
    {:else}
        <div class="stage">
            {#key page.url.pathname}
                <div class="page" in:period out:leave>
                    {@render children()}
                </div>
            {/key}
        </div>

        {#if open.mode !== "none"}
            <TransactionDialog
                {open}
                onedit={() => open.mode === "view" && show({ mode: "edit", id: open.id })}
                ondismiss={() => show({ mode: "none" }, true)}
                onclose={closeDialog}
                ondone={onSaved}
                ondelete={() => show({ mode: "none" }, true)}
            />
        {/if}
    {/if}
</div>

<style>
    .finance {
        display: flex;
        flex-direction: column;
    }

    .notice {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
        margin: 0 0 var(--space-4);
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--warning);
        border-radius: var(--radius);
        color: var(--text);
        font-size: var(--text-sm);
    }
</style>
