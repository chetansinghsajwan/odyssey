<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import FileText from "@lucide/svelte/icons/file-text";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import X from "@lucide/svelte/icons/x";
    import { untrack } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { formatDayWithYear, formatMoment } from "@odyssey/mochi/dates.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { lookOf } from "#lib/finance/category-color.ts";
    import { frequencyLabel } from "#lib/finance/recurring.ts";
    import { formatBytes, receiptAccept, receiptProblem } from "#lib/finance/receipt.ts";
    import { openReceipt } from "#lib/finance/receipt-open.ts";
    import { accountName, signedAmount } from "#lib/finance/row.ts";
    import { payeeStats } from "#lib/finance/transactions.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { panel } from "@odyssey/mochi/motion.ts";
    import ProjectBadge from "../projects/ProjectBadge.svelte";
    import TagChip from "../tasks/TagChip.svelte";
    import { tagsByIds } from "#lib/tasks/tags.ts";
    import CategoryBadge from "./CategoryBadge.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    let {
        id,
        onedit,
        onclose,
    }: { id: string; onedit: () => void; onclose: () => void } = $props();

    /** A transaction from another month, which the month's list does not hold. */
    let fetched = $state<Transaction | null>(null);
    let loadMessage = $state<string | null>(null);
    let message = $state<string | null>(null);
    let isBusy = $state(false);
    let fileInput = $state<HTMLInputElement>();

    const tx = $derived(finance.transactionById(id) ?? (fetched?.id === id ? fetched : null));
    const rule = $derived(tx?.recurringRuleId ? finance.rulesById.get(tx.recurringRuleId) : undefined);
    const look = $derived(tx ? lookOf(tx.categoryId, finance.categoriesById) : null);
    const txTags = $derived(tx ? tagsByIds(finance.tags, tx.tagIds) : []);
    const stats = $derived(tx ? payeeStats(finance.monthTransactions, tx.payee, tx.kind) : null);

    // Ask the server for a transaction the loaded month does not hold, once the month has loaded.
    $effect(() => {
        const wanted = id;

        if (finance.monthState !== "ready" || finance.transactionById(wanted)) {
            return;
        }

        if (untrack(() => fetched?.id) === wanted) {
            return;
        }

        loadMessage = null;

        void finance.api.getTransaction(wanted).then((answer) => {
            if (wanted !== id) {
                return;
            }

            if (answer.ok) {
                fetched = answer.data;
            } else {
                loadMessage = answer.message;
            }
        });
    });

    /** What kind of transaction it is and with whom, such as `Expense to Swiggy`. */
    function heading(item: Transaction): string {
        if (item.kind === "transfer") {
            return "Transfer";
        }

        const kind = item.kind === "income" ? "Income" : "Expense";
        const link = item.kind === "income" ? "from" : "to";

        return item.payee ? `${kind} ${link} ${item.payee}` : kind;
    }

    /** Asks before deleting, then removes the transaction and closes the panel. */
    async function remove() {
        if (!tx || !await ask(`Delete this ${tx.kind} of ${formatMoney(tx.amountMinor, { currency: tx.currencyCode })}?`)) {
            return;
        }

        isBusy = true;
        message = null;

        const answer = await finance.deleteTransaction(tx.id);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        onclose();
    }

    /** Opens the receipt in a new tab. */
    async function open() {
        if (!tx?.receipt) {
            return;
        }

        message = await openReceipt(finance.api, tx.id, tx.receipt.fileName);
    }

    /** Uploads the chosen file as the transaction's receipt, replacing any it has. */
    async function replace(event: Event & { currentTarget: HTMLInputElement }) {
        const file = event.currentTarget.files?.[0];
        event.currentTarget.value = "";

        if (!tx || !file) {
            return;
        }

        const problem = receiptProblem(file);
        if (problem) {
            message = problem;

            return;
        }

        isBusy = true;
        message = null;

        const answer = await finance.attachReceipt(tx.id, file);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;
        }
    }

    /** Removes the receipt after asking. */
    async function removeReceipt() {
        if (!tx || !await ask("Remove the receipt from this transaction?")) {
            return;
        }

        isBusy = true;
        message = null;

        const answer = await finance.removeReceipt(tx.id);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;
        }
    }
</script>

<aside class="panel" aria-label="Transaction" in:panel>
    <header class="head">
        <h2>{tx ? heading(tx) : "Transaction"}</h2>

        {#if tx}
            <IconButton icon={Pencil} label="Edit transaction" onclick={onedit} />
        {/if}

        <IconButton icon={X} label="Close" hint="Esc" onclick={onclose} />
    </header>

    {#if loadMessage}
        <p class="form-error pad" role="alert">{loadMessage}</p>
    {:else if !tx}
        <div class="pad"><Skeleton rows={3} /></div>
    {:else}
        <div class="body">
            <p class="big {tx.kind}">{signedAmount(tx)}</p>

            <dl class="meta">
                <dt>Date</dt>
                <dd>{formatDayWithYear(tx.occurredOn)}</dd>

                {#if tx.kind === "transfer"}
                    <dt>From</dt>
                    <dd>{accountName(tx.accountId, finance.lookup)}</dd>
                    <dt>To</dt>
                    <dd>{accountName(tx.toAccountId, finance.lookup)}</dd>
                {:else}
                    <dt>Account</dt>
                    <dd>{accountName(tx.accountId, finance.lookup)}</dd>
                    <dt>Category</dt>
                    <dd>
                        {#if look}
                            <CategoryBadge name={look.name} color={look.color} size={20} />
                            {look.name}
                        {/if}
                    </dd>
                {/if}

                <dt>Project</dt>
                <dd>
                    {#if tx.projectId}
                        <ProjectBadge projectId={tx.projectId} />
                    {:else}
                        <span class="muted">No project</span>
                    {/if}
                </dd>

                {#if tx.payee}
                    <dt>Payee</dt>
                    <dd>{tx.payee}</dd>
                {/if}

                <dt>Tags</dt>
                <dd>
                    {#each txTags as tag (tag.id)}
                        <TagChip name={tag.name} color={tag.color} />
                    {:else}
                        <span class="muted">None</span>
                    {/each}
                </dd>

                <dt>Repeats</dt>
                <dd>{rule ? frequencyLabel(rule.frequency) : "Does not repeat"}</dd>
            </dl>

            {#if tx.note}
                <section class="sec">
                    <h3>Notes</h3>
                    <p>{tx.note}</p>
                </section>
            {/if}

            <section class="sec">
                <h3>Receipt</h3>

                {#if tx.receipt}
                    <div class="file">
                        <span class="thumb"><FileText size={20} aria-hidden="true" /></span>
                        <span class="file-text">
                            <span class="file-name">{tx.receipt.fileName}</span>
                            <span class="hint">{formatBytes(tx.receipt.sizeBytes)}</span>
                        </span>
                        <button class="quiet small" type="button" onclick={open}>
                            Open
                        </button>
                    </div>
                    <div class="file-actions">
                        <button
                            class="link-button"
                            type="button"
                            disabled={isBusy}
                            onclick={() => fileInput?.click()}
                        >
                            Replace receipt
                        </button>
                        <button
                            class="link-button"
                            type="button"
                            disabled={isBusy}
                            onclick={removeReceipt}
                        >
                            Remove receipt
                        </button>
                    </div>
                {:else}
                    <p class="muted">No receipt.</p>
                    <div class="file-actions">
                        <button
                            class="link-button"
                            type="button"
                            disabled={isBusy}
                            onclick={() => fileInput?.click()}
                        >
                            Attach a receipt
                        </button>
                    </div>
                {/if}

                <input
                    bind:this={fileInput}
                    type="file"
                    accept={receiptAccept}
                    hidden
                    onchange={replace}
                />
            </section>

            {#if stats && stats.count > 0}
                <div class="stat">
                    <span>
                        {tx.payee} this month
                        <b>{stats.count} {stats.count === 1 ? "payment" : "payments"}</b>
                    </span>
                    <span>Total <b>{formatMoney(stats.totalMinor, { currency: tx.currencyCode })}</b></span>
                    <span>Average <b>{formatMoney(stats.averageMinor, { currency: tx.currencyCode })}</b></span>
                </div>
            {/if}

            {#if message}
                <p class="form-error" role="alert">{message}</p>
            {/if}
        </div>

        <footer class="foot">
            <IconButton icon={Trash} label="Delete transaction" kind="danger" disabled={isBusy} onclick={remove} />
            <span class="hint end">
                Added {formatMoment(tx.createdAt)}.
                {#if tx.updatedAt !== tx.createdAt}
                    Edited {formatMoment(tx.updatedAt)}.
                {/if}
            </span>
        </footer>
    {/if}
</aside>

<style>
    /* Below 64rem the panel covers the screen: beside a list it would leave the list too narrow. */
    .panel {
        position: fixed;
        inset: 0;
        z-index: 20;
        display: flex;
        flex-direction: column;
        min-width: 0;
        padding-top: env(safe-area-inset-top);
        padding-bottom: env(safe-area-inset-bottom);
        overflow: hidden;
        background: var(--surface);
    }

    .body {
        flex: 1;
    }

    @media (min-width: 64rem) {
        .panel {
            position: static;
            z-index: auto;
            flex: 0 0 26.5rem;
            align-self: flex-start;
            max-height: calc(100dvh - 7rem);
            padding-top: var(--space-4);
            padding-bottom: var(--space-4);
            border: 1px solid var(--border);
            border-radius: var(--radius-large);
        }

        .body {
            flex: initial;
        }
    }

    .head,
    .foot {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-3) var(--space-4);
    }

    .head {
        border-bottom: 1px solid var(--border);
    }

    .foot {
        border-top: 1px solid var(--border);
    }

    h2 {
        flex: 1;
        min-width: 0;
        margin: 0;
        overflow: hidden;
        font-size: var(--text-md);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .small {
        padding: var(--space-1) var(--space-2);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .body {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        padding: var(--space-4);
        overflow-y: auto;
    }

    .pad {
        margin: 0;
        padding: var(--space-4);
    }

    .muted,
    .hint {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    p.muted {
        margin: 0;
        font-size: var(--text-sm);
    }

    .big {
        margin: 0;
        font-size: var(--text-2xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .big.income {
        color: var(--success);
    }

    .big.transfer {
        color: var(--text-muted);
    }

    .meta {
        display: grid;
        grid-template-columns: 5.5rem 1fr;
        gap: var(--space-2) var(--space-3);
        align-items: center;
        margin: 0;
        font-size: var(--text-sm);
    }

    dt {
        color: var(--text-muted);
    }

    dd {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        margin: 0;
    }

    .sec {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
    }

    .sec h3 {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .sec p {
        margin: 0;
        font-size: var(--text-sm);
        white-space: pre-wrap;
    }

    .file {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        font-size: var(--text-sm);
    }

    .thumb {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 2.75rem;
        height: 3.5rem;
        border: 1px solid var(--border);
        border-radius: 5px;
        background: var(--bg);
        color: var(--text-muted);
    }

    .file-text {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .file-name {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .file-actions {
        display: flex;
        gap: var(--space-4);
        font-size: var(--text-sm);
        color: var(--text-muted);
    }

    .stat {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-4);
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .stat b {
        display: block;
        color: var(--text);
        font-size: var(--text-md);
        font-variant-numeric: tabular-nums;
    }

    .end {
        flex: 1;
        text-align: right;
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }
</style>
