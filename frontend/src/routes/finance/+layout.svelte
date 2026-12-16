<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { untrack } from "svelte";
    import { page } from "$app/state";
    import FinanceHeader from "#lib/components/finance/FinanceHeader.svelte";
    import TransactionDialog from "#lib/components/finance/TransactionDialog.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { leave, period } from "#lib/motion.ts";
    import { transactionSelection } from "#lib/selection/current.ts";
    import { showTransaction } from "#lib/finance/navigate.ts";
    import { parseTxQuery, type TxOpenState } from "#lib/finance/tx-query.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { session } from "#lib/session/current.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    const open = $derived(parseTxQuery(page.url.searchParams));
    const isTransactionsPage = $derived(page.url.pathname.replace(/\/$/, "") === "/finance");

    // Load the finance data once someone is signed in, and forget it when they sign out.
    $effect(() => {
        if (session.status === "signed-in" && untrack(() => finance.state) === "idle") {
            void finance.load();
        }

        if (session.status === "signed-out") {
            finance.reset();
        }
    });

    /** Moves to another open state by changing the page address. */
    function show(state: TxOpenState, replace = false) {
        void showTransaction(state, replace);
    }

    /** Closes the dialog: an edit goes back to the transaction's panel, and a new one just closes. */
    function closeDialog() {
        show(open.mode === "edit" ? { mode: "view", id: open.id } : { mode: "none" }, true);
    }

    /** After a save: show the saved transaction beside the list, or just close on other pages. */
    function onSaved(tx: Transaction, notice: string | null) {
        finance.notice = notice;
        show(isTransactionsPage ? { mode: "view", id: tx.id } : { mode: "none" }, true);
    }

    /** Returns true when the key press is going into a field, where letters are text. */
    function isTyping(target: EventTarget | null): boolean {
        return (
            target instanceof HTMLElement &&
            (target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName))
        );
    }

    /** N opens a new transaction when not typing, and Esc closes the panel. */
    function onkeydown(event: KeyboardEvent) {
        if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) {
            return;
        }

        if (event.key === "Escape" && transactionSelection.size > 0) {
            transactionSelection.clear();

            return;
        }

        if (event.key === "n" && open.mode === "none" && !isTyping(event.target)) {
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
    <title>Finance</title>
</svelte:head>

<div class="finance">
    <FinanceHeader />

    {#if finance.notice}
        <p class="notice" role="status">
            <span>{finance.notice}</span>
            <button
                class="icon-button"
                type="button"
                aria-label="Dismiss"
                onclick={() => (finance.notice = null)}
            >
                <X size={14} aria-hidden="true" />
            </button>
        </p>
    {/if}

    {#if finance.state === "failed"}
        <div class="card">
            <p class="form-error" role="alert">{finance.message}</p>
            <button class="button" type="button" onclick={() => finance.load()}>Try again</button>
        </div>
    {:else if finance.state !== "ready"}
        <p class="muted">Loading…</p>
    {:else}
        <div class="stage">
            {#key page.url.pathname}
                <div class="page" in:period out:leave>
                    {@render children()}
                </div>
            {/key}
        </div>

        {#if open.mode === "new"}
            <TransactionDialog onclose={closeDialog} ondone={onSaved} ondelete={closeDialog} />
        {:else if open.mode === "edit"}
            {#key open.id}
                <TransactionDialog
                    id={open.id}
                    onclose={closeDialog}
                    ondone={onSaved}
                    ondelete={() => show({ mode: "none" }, true)}
                />
            {/key}
        {/if}
    {/if}
</div>

<style>
    .finance {
        display: flex;
        flex-direction: column;
    }

    .muted {
        color: var(--text-muted);
    }

    .notice {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.75rem;
        margin: 0 0 1rem;
        padding: 0.5rem 0.75rem;
        border: 1px solid var(--yellow);
        border-radius: var(--radius);
        color: var(--text);
        font-size: var(--text-sm);
    }
</style>
