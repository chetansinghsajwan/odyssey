<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import FileText from "@lucide/svelte/icons/file-text";
    import Paperclip from "@lucide/svelte/icons/paperclip";
    import Pencil from "@lucide/svelte/icons/pencil";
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
    import ProjectBadge from "../projects/ProjectBadge.svelte";
    import TagChip from "@odyssey/mochi/components/TagChip.svelte";
    import { tagsByIds } from "#lib/tasks/tags.ts";
    import CategoryBadge from "./CategoryBadge.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import DeleteMenu from "@odyssey/mochi/components/DeleteMenu.svelte";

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

    /** Asks before deleting, then removes the transaction and closes the dialog. */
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

<!-- The read-only side of the transaction dialog. The edit form shares its header buttons. -->
<div class="view">
    <DialogHeader>
        {#snippet left()}
            <Button round icon={X} label="Close" hint="Esc" onclick={onclose} />
        {/snippet}

        {#snippet right()}
            {#if tx}
                <DeleteMenu label="Delete transaction" ondelete={remove} />
                <Button round icon={Pencil} label="Edit transaction" kind="primary" onclick={onedit} />
            {/if}
        {/snippet}
    </DialogHeader>

    {#if loadMessage}
        <p class="form-error pad" role="alert">{loadMessage}</p>
    {:else if !tx}
        <div class="pad"><Skeleton rows={3} /></div>
    {:else}
        <div class="body">
            <!-- The head: what it was, how much, with whom and when. -->
            <div class="head">
                {#if look && tx.kind !== "transfer"}
                    <span class="icon"><CategoryBadge name={look.name} color={look.color} size={56} /></span>
                {/if}
                <p class="big {tx.kind}">{signedAmount(tx)}</p>
                <h2>{heading(tx)}</h2>
                <p class="when">{formatDayWithYear(tx.occurredOn)}</p>
            </div>

            <!-- The details as grouped rows. A detail that is not set is left out. -->
            <dl class="rows">
                {#if tx.kind === "transfer"}
                    <div class="line">
                        <dt>From</dt>
                        <dd>{accountName(tx.accountId, finance.lookup)}</dd>
                    </div>
                    <div class="line">
                        <dt>To</dt>
                        <dd>{accountName(tx.toAccountId, finance.lookup)}</dd>
                    </div>
                {:else}
                    <div class="line">
                        <dt>Account</dt>
                        <dd>{accountName(tx.accountId, finance.lookup)}</dd>
                    </div>
                    {#if look}
                        <div class="line">
                            <dt>Category</dt>
                            <dd>{look.name}</dd>
                        </div>
                    {/if}
                {/if}

                {#if tx.projectId}
                    <div class="line">
                        <dt>Project</dt>
                        <dd><ProjectBadge projectId={tx.projectId} /></dd>
                    </div>
                {/if}

                {#if txTags.length > 0}
                    <div class="line">
                        <dt>Tags</dt>
                        <dd>
                            {#each txTags as tag (tag.id)}
                                <TagChip name={tag.name} color={tag.color} />
                            {/each}
                        </dd>
                    </div>
                {/if}

                {#if rule}
                    <div class="line">
                        <dt>Repeats</dt>
                        <dd>{frequencyLabel(rule.frequency)}</dd>
                    </div>
                {/if}
            </dl>

            {#if tx.note}
                <section class="rows notes" aria-label="Notes">
                    <h3>Notes</h3>
                    <p class="note selectable">{tx.note}</p>
                </section>
            {/if}

            <!-- The receipt as a tile, or a dashed tile that attaches one. -->
            {#if tx.receipt}
                <div class="rows file">
                    <span class="thumb"><FileText size={20} aria-hidden="true" /></span>
                    <span class="file-text">
                        <span class="file-name">{tx.receipt.fileName}</span>
                        <span class="hint">{formatBytes(tx.receipt.sizeBytes)}</span>
                    </span>
                    <Button kind="quiet" small onclick={open}>Open</Button>
                </div>
                <div class="file-actions">
                    <Button kind="link" disabled={isBusy} onclick={() => fileInput?.click()}>Replace receipt</Button>
                    <Button kind="link" disabled={isBusy} onclick={removeReceipt}>Remove receipt</Button>
                </div>
            {:else}
                <button class="attach" type="button" disabled={isBusy} onclick={() => fileInput?.click()}>
                    <Paperclip size={16} aria-hidden="true" />
                    Attach a receipt
                </button>
            {/if}

            <input bind:this={fileInput} type="file" accept={receiptAccept} hidden onchange={replace} />

            {#if stats && stats.count > 0}
                <section class="stats" aria-label="{tx.payee} this month">
                    <h3>{tx.payee} this month</h3>
                    <div class="tiles">
                        <div class="tile">
                            <span>Payments</span>
                            <b>{stats.count}</b>
                        </div>
                        <div class="tile">
                            <span>Total</span>
                            <b>{formatMoney(stats.totalMinor, { currency: tx.currencyCode })}</b>
                        </div>
                        <div class="tile">
                            <span>Average</span>
                            <b>{formatMoney(stats.averageMinor, { currency: tx.currencyCode })}</b>
                        </div>
                    </div>
                </section>
            {/if}

            {#if message}
                <p class="form-error" role="alert">{message}</p>
            {/if}

            <p class="hint stamp">
                Added {formatMoment(tx.createdAt)}.
                {#if tx.updatedAt !== tx.createdAt}
                    Edited {formatMoment(tx.updatedAt)}.
                {/if}
            </p>
        </div>
    {/if}
</div>

<style>
    /* The dialog keeps its height, so only the body scrolls under the header. */
    .view {
        display: flex;
        flex-direction: column;
        height: 100%;
        max-height: calc(100dvh - 2rem);
    }

    .body {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: var(--space-3);
        min-height: 0;
        padding: var(--space-2) var(--space-4) max(var(--space-6), env(safe-area-inset-bottom));
        overflow-y: auto;
    }

    .pad {
        margin: 0;
        padding: var(--space-4);
    }

    .hint {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .head {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-2) 0 var(--space-4);
        text-align: center;
    }

    .icon {
        display: flex;
        margin-bottom: var(--space-2);
    }

    .big {
        margin: 0;
        font-size: var(--text-2xl);
        font-weight: 600;
        letter-spacing: -0.02em;
        font-variant-numeric: tabular-nums;
    }

    .big.income {
        color: var(--success);
    }

    .big.transfer {
        color: var(--text-muted);
    }

    h2 {
        margin: 0;
        font-size: var(--text-md);
        font-weight: 600;
        overflow-wrap: anywhere;
    }

    .when {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    /* A rounded group of rows on a soft background, like a phone's settings list. */
    .rows {
        margin: 0;
        border-radius: var(--radius-large);
        background: var(--soft);
        font-size: var(--text-sm);
    }

    .line {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
        min-height: 2.75rem;
        padding: var(--space-2) var(--space-3);
    }

    .line + .line {
        border-top: 1px solid var(--border);
    }

    dt {
        flex: none;
        color: var(--text-muted);
    }

    dd {
        display: flex;
        flex-wrap: wrap;
        justify-content: flex-end;
        gap: var(--space-1);
        min-width: 0;
        margin: 0;
        text-align: end;
        overflow-wrap: anywhere;
    }

    .notes {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        padding: var(--space-3);
    }

    h3 {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .note {
        margin: 0;
        white-space: pre-wrap;
    }

    .file {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-2) var(--space-3);
    }

    .thumb {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 2.5rem;
        height: 3rem;
        border-radius: var(--radius);
        background: var(--surface);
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
        padding: 0 var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .attach {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: var(--space-2);
        min-height: 2.75rem;
        border: 1px dashed var(--border);
        border-radius: var(--radius-large);
        background: transparent;
        color: var(--text-muted);
        font: inherit;
        font-size: var(--text-sm);
        cursor: pointer;
    }

    @media (hover: hover) {
        .attach:hover {
            border-color: var(--accent);
            color: var(--accent);
        }
    }

    .stats {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding-top: var(--space-2);
    }

    .stats h3 {
        padding: 0 var(--space-1);
    }

    .tiles {
        display: grid;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        gap: var(--space-2);
    }

    .tile {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding: var(--space-2) var(--space-3);
        border-radius: var(--radius-large);
        background: var(--soft);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .tile b {
        overflow: hidden;
        color: var(--text);
        font-size: var(--text-md);
        font-variant-numeric: tabular-nums;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .stamp {
        margin: 0;
        text-align: center;
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }
</style>
