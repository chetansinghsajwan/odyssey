<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import Repeat from "@lucide/svelte/icons/repeat";
    import Trash from "@lucide/svelte/icons/trash";
    import X from "@lucide/svelte/icons/x";
    import { finance } from "#lib/finance/current.ts";
    import { formatMoment } from "#lib/finance/dates.ts";
    import { frequencyLabel, repeatChoices } from "#lib/finance/recurring.ts";
    import { buildInput, type TxFields } from "#lib/finance/tx-form.ts";
    import { saveTransaction } from "#lib/finance/tx-save.ts";
    import type { Transaction, TransactionKind } from "#lib/finance/types.ts";
    import AmountField from "./AmountField.svelte";
    import ReceiptField from "./ReceiptField.svelte";
    import Segmented from "../Segmented.svelte";
    import TagField from "./TagField.svelte";

    let {
        initial,
        tx,
        onclose,
        ondone,
        ondelete,
    }: {
        /** The fields the form starts with. */
        initial: TxFields;

        /** The transaction being edited, or undefined when creating one. */
        tx?: Transaction;
        onclose: () => void;
        ondone: (tx: Transaction, notice: string | null) => void;
        ondelete: () => void;
    } = $props();

    // The form is made for one transaction, so it keeps its own copy of the starting fields.
    // svelte-ignore state_referenced_locally
    let fields = $state<TxFields>({ ...initial });
    // svelte-ignore state_referenced_locally
    let receiptFile = $state<File | null>(null);
    let removeReceipt = $state(false);
    let message = $state<string | null>(null);
    let isSaving = $state(false);
    let form = $state<HTMLFormElement>();

    const mode = $derived(tx ? "edit" : "create");
    const rule = $derived(tx?.recurringRuleId ? finance.rulesById.get(tx.recurringRuleId) : undefined);
    const hasAccounts = $derived(finance.accounts.length > 0);

    const kinds: { value: TransactionKind; label: string }[] = [
        { value: "expense", label: "Expense" },
        { value: "income", label: "Income" },
        { value: "transfer", label: "Transfer" },
    ];

    const payeeLabel = $derived(
        fields.kind === "income" ? "Who paid you?" : fields.kind === "transfer" ? "Label" : "Payee",
    );

    /** Saves the transaction, then its receipt, and reports back to the page. */
    async function submit(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        const built = buildInput(fields, mode);
        if (!built.ok) {
            message = built.message;

            return;
        }

        isSaving = true;

        const result = await saveTransaction(
            finance,
            tx ? { mode: "edit", id: tx.id } : { mode: "create" },
            built.input,
            { file: receiptFile, removeExisting: removeReceipt },
        );

        isSaving = false;

        if (!result.ok) {
            message = result.message;

            return;
        }

        ondone(result.tx, result.notice);
    }

    /** Asks before deleting the transaction being edited. */
    async function remove() {
        if (!tx || !confirm("Delete this transaction?")) {
            return;
        }

        isSaving = true;
        message = null;

        const answer = await finance.deleteTransaction(tx.id);
        isSaving = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        ondelete();
    }

    /** Submits the form with Ctrl+Enter, or Cmd+Enter on a Mac, from any field. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            form?.requestSubmit();
        }
    }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<form bind:this={form} class="form" novalidate onsubmit={submit} {onkeydown}>
    <header class="head">
        <h2>{tx ? "Edit transaction" : "Add transaction"}</h2>
        <kbd>Esc</kbd>
        <button class="icon-button flat" type="button" aria-label="Close" onclick={onclose}>
            <X size={16} aria-hidden="true" />
        </button>
    </header>

    <div class="body">
        {#if !hasAccounts}
            <p class="form-error" role="alert">
                There is no account yet. <a href="/finance/manage">Add an account</a>, then come back to add a transaction.
            </p>
        {/if}

        <Segmented
            options={kinds}
            value={fields.kind}
            label="Kind of transaction"
            onchange={(kind) => (fields.kind = kind)}
        />

        <AmountField bind:value={fields.amountText} kind={fields.kind} />

        <div class="row">
            <label class="field">
                <span>Date</span>
                <input type="date" required bind:value={fields.date} />
            </label>

            <label class="field">
                <span>{fields.kind === "transfer" ? "From account" : "Account"}</span>
                <select bind:value={fields.accountId}>
                    {#each finance.accounts as account (account.id)}
                        <option value={account.id}>{account.name}</option>
                    {/each}
                </select>
            </label>
        </div>

        {#if fields.kind === "transfer"}
            <label class="field">
                <span>To account</span>
                <select bind:value={fields.toAccountId}>
                    <option value="">Choose an account</option>
                    {#each finance.accounts.filter((a) => a.id !== fields.accountId) as account (account.id)}
                        <option value={account.id}>{account.name}</option>
                    {/each}
                </select>
            </label>
        {/if}

        <div class="row">
            {#if fields.kind !== "transfer"}
                <label class="field">
                    <span>Category</span>
                    <select bind:value={fields.categoryId}>
                        <option value="">No category</option>
                        {#each finance.categories as category (category.id)}
                            <option value={category.id}>{category.name}</option>
                        {/each}
                    </select>
                </label>
            {/if}

            <label class="field">
                <span>{payeeLabel}</span>
                <input type="text" autocomplete="off" bind:value={fields.payee} />
            </label>
        </div>

        <label class="field">
            <span>Notes</span>
            <textarea rows="2" bind:value={fields.note}></textarea>
        </label>

        <TagField bind:tagIds={fields.tagIds} />

        <ReceiptField
            bind:file={receiptFile}
            bind:removeExisting={removeReceipt}
            existing={tx?.receipt}
        />

        <div class="row repeat">
            {#if tx}
                <div class="field">
                    <span>Repeats</span>
                    <p class="static">
                        <Repeat size={14} aria-hidden="true" />
                        {rule ? frequencyLabel(rule.frequency) : "Does not repeat"}
                    </p>
                </div>
                <p class="hint">A repeat is changed from the upcoming list, not here.</p>
            {:else}
                <label class="field">
                    <span>Repeats</span>
                    <select bind:value={fields.repeat}>
                        {#each repeatChoices as choice (choice.value)}
                            <option value={choice.value}>{choice.label}</option>
                        {/each}
                    </select>
                </label>
                <p class="hint">Pick monthly, weekly or yearly for rent, bills and salary.</p>
            {/if}
        </div>

        {#if message}
            <p class="form-error" role="alert">{message}</p>
        {/if}
    </div>

    <footer class="foot">
        {#if tx}
            <button class="button button-danger" type="button" disabled={isSaving} onclick={remove}>
                <Trash size={14} aria-hidden="true" />
                Delete
            </button>
        {/if}

        <span class="hint grow">
            {tx ? `Edited ${formatMoment(tx.updatedAt)}` : "Amounts are in Indian rupees."}
        </span>

        <button class="button button-quiet" type="button" onclick={onclose}>Cancel</button>
        <button class="button" type="submit" disabled={isSaving || !hasAccounts}>
            <Check size={14} aria-hidden="true" />
            {tx ? "Save transaction" : "Add transaction"}
            <kbd title="Ctrl and Enter">Ctrl+Enter</kbd>
        </button>
    </footer>
</form>

<style>
    .form {
        display: flex;
        flex-direction: column;
        max-height: calc(100dvh - 2rem);
    }

    .head,
    .foot {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1.25rem;
    }

    .head {
        border-bottom: 1px solid var(--border);
    }

    .foot {
        flex-wrap: wrap;
        border-top: 1px solid var(--border);
    }

    h2 {
        flex: 1;
        margin: 0;
        font-size: var(--text-base);
    }

    .flat {
        border-color: transparent;
        color: var(--text-muted);
    }

    kbd {
        padding: 0 0.3rem;
        border: 1px solid var(--border);
        border-radius: 5px;
        color: var(--text-muted);
        font: inherit;
        font-size: var(--text-2xs);
        font-weight: 500;
    }

    .button kbd {
        border-color: color-mix(in srgb, var(--accent-text) 40%, transparent);
        color: inherit;
        opacity: 0.8;
    }

    .body {
        display: flex;
        flex-direction: column;
        gap: 0.875rem;
        padding: 1.125rem 1.25rem;
        overflow-y: auto;
    }

    .field {
        margin-bottom: 0;
    }

    .row {
        display: flex;
        gap: 0.75rem;
    }

    .row > :global(*) {
        flex: 1;
        min-width: 0;
    }

    .repeat {
        align-items: flex-end;
    }

    .repeat .hint {
        padding-bottom: 0.5rem;
    }

    .static {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        margin: 0;
        padding: 0.5rem 0;
        font-size: var(--text-sm);
    }

    .hint {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .grow {
        flex: 1;
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }

    @media (max-width: 48rem) {
        .row {
            flex-direction: column;
        }

        .button kbd {
            display: none;
        }
    }
</style>
