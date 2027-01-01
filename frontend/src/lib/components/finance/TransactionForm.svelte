<script lang="ts">
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import Check from "@lucide/svelte/icons/check";
    import Repeat from "@lucide/svelte/icons/repeat";
    import X from "@lucide/svelte/icons/x";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { formatMoment } from "@odyssey/mochi/dates.ts";
    import { frequencyLabel, repeatChoices } from "#lib/finance/recurring.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { buildInput, type TxField, type TxFields } from "#lib/finance/tx-form.ts";
    import { saveTransaction } from "#lib/finance/tx-save.ts";
    import type { Transaction, TransactionKind } from "#lib/finance/types.ts";
    import DatePicker from "@odyssey/mochi/components/DatePicker.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import AmountField from "./AmountField.svelte";
    import ReceiptField from "./ReceiptField.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import TagPicker from "../TagPicker.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import DeleteMenu from "@odyssey/mochi/components/DeleteMenu.svelte";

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

    const accountOptions = $derived(finance.accounts.map((account) => ({ value: account.id, label: account.name })));
    const toAccountOptions = $derived([
        { value: "", label: "Choose an account" },
        ...accountOptions.filter((account) => account.value !== fields.accountId),
    ]);
    const categoryOptions = $derived([
        { value: "", label: "No category" },
        ...finance.categories.map((category) => ({ value: category.id, label: category.name })),
    ]);
    const projectChoices = $derived(projectOptions(projects.items, { keep: fields.projectId }));
    // svelte-ignore state_referenced_locally
    let receiptFile = $state<File | null>(null);
    let removeReceipt = $state(false);
    let message = $state<string | null>(null);

    /** The field the message is about, or null when it is about the whole form. */
    let failedField = $state<TxField | null>(null);
    let isSaving = $state(false);

    /** The `updatedAt` the next save expects: the opened copy's, until a refused save reloads it. */
    let seenUpdatedAt = $state<string>();
    let form = $state<HTMLFormElement>();

    const mode = $derived(tx ? "edit" : "create");

    /** True when the form differs from where it started, so there is something to save or lose. */
    const isChanged = $derived(
        JSON.stringify(fields) !== JSON.stringify(initial) || receiptFile !== null || removeReceipt,
    );

    /** The currency of the amount: the one the chosen account keeps, which a transaction cannot change. */
    const currency = $derived(finance.accountsById.get(fields.accountId)?.currencyCode ?? displayCurrency.code);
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

    /** Closes the form, asking first when that would throw changes away. */
    async function close() {
        if (isChanged && !(await ask("Discard your changes to this transaction?", "Discard"))) {
            return;
        }

        onclose();
    }

    /** Saves the transaction, then its receipt, and reports back to the page. */
    async function submit(event: SubmitEvent) {
        event.preventDefault();

        // Ctrl+Enter skips the disabled save button, so an unchanged form is caught here.
        if (!isChanged) {
            return;
        }

        message = null;
        failedField = null;

        const built = buildInput(fields, mode, currency);
        if (!built.ok) {
            message = built.message;
            failedField = built.field;

            return;
        }

        isSaving = true;

        const result = await saveTransaction(
            finance,
            tx ? { mode: "edit", id: tx.id, updatedAt: seenUpdatedAt ?? tx.updatedAt } : { mode: "create" },
            built.input,
            { file: receiptFile, removeExisting: removeReceipt },
        );

        isSaving = false;

        if (!result.ok) {
            message = result.message;

            // A refusal reloads the month, so a second try replaces the newer copy on purpose.
            seenUpdatedAt = tx ? finance.transactionById(tx.id)?.updatedAt : undefined;

            return;
        }

        ondone(result.tx, result.notice);
    }

    /** Asks before deleting the transaction being edited. */
    async function remove() {
        if (!tx || !await ask("Delete this transaction?")) {
            return;
        }

        isSaving = true;
        message = null;
        failedField = null;

        const answer = await finance.deleteTransaction(tx.id);
        isSaving = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        ondelete();
    }

    /** Submits the form with Ctrl+Enter, or Cmd+Enter on a Mac, from any field. Escape closes like the close button. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Escape" && !event.defaultPrevented) {
            event.preventDefault();
            void close();

            return;
        }

        if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            form?.requestSubmit();
        }
    }
</script>

{#snippet fieldError(field: TxField)}
    {#if message && failedField === field}
        <p class="form-error" role="alert">{message}</p>
    {/if}
{/snippet}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<form bind:this={form} class="form" novalidate onsubmit={submit} {onkeydown}>
    <DialogHeader>
        {#snippet left()}
            <Button
                round
                icon={X}
                label={isChanged ? "Close without saving" : "Close"}
                kind={isChanged ? "danger" : undefined}
                onclick={close}
            />
        {/snippet}

        {#snippet right()}
            {#if tx}
                <DeleteMenu label="Delete transaction" ondelete={remove} />
            {/if}
            <Button
                round
                icon={Check}
                label={tx ? "Save transaction" : "Add transaction"}
                hint="Ctrl+Enter"
                type="submit"
                disabled={isSaving || !hasAccounts || !isChanged}
            />
        {/snippet}
    </DialogHeader>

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

        <AmountField bind:value={fields.amountText} kind={fields.kind} {currency} />
        {@render fieldError("amount")}

        <div class="row">
            <label class="field">
                <span>Date</span>
                <DatePicker required bind:value={fields.date} />
                {@render fieldError("date")}
            </label>

            <label class="field">
                <span>{fields.kind === "transfer" ? "From account" : "Account"}</span>
<Select options={accountOptions} bind:value={fields.accountId} />
                {@render fieldError("account")}
            </label>
        </div>

        {#if fields.kind === "transfer"}
            <label class="field">
                <span>To account</span>
<Select options={toAccountOptions} bind:value={fields.toAccountId} />
                {@render fieldError("toAccount")}
            </label>
        {/if}

        <div class="row">
            {#if fields.kind !== "transfer"}
                <label class="field">
                    <span>Category</span>
                    <Select options={categoryOptions} bind:value={fields.categoryId} />
                </label>
            {/if}

            <label class="field">
                <span>{payeeLabel}</span>
                <input type="text" autocomplete="off" bind:value={fields.payee} />
            </label>
        </div>

        <label class="field">
            <span>Project</span>
            <Select options={projectChoices} bind:value={fields.projectId} />
        </label>

        <label class="field">
            <span>Notes</span>
            <textarea rows="2" bind:value={fields.note}></textarea>
        </label>

        <TagPicker
            label="Tags"
            tags={finance.tags}
            bind:tagIds={fields.tagIds}
            create={async (name) => {
                const answer = await finance.ensureTag(name);

                return answer.ok ? { ok: true, id: answer.data.id } : answer;
            }}
        />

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
                    <Select options={repeatChoices} bind:value={fields.repeat} />
                </label>
                <p class="hint">Pick monthly, weekly or yearly for rent, bills and salary.</p>
            {/if}
        </div>

        {#if message && failedField === null}
            <p class="form-error" role="alert">{message}</p>
        {/if}

        <p class="hint">{tx ? `Edited ${formatMoment(tx.updatedAt)}` : `Amounts are in ${currency}.`}</p>
    </div>
</form>

<style>
    /* The dialog keeps its height, so only the body scrolls under the header. */
    .form {
        display: flex;
        flex-direction: column;
        height: 100%;
        max-height: calc(100dvh - 2rem);
    }

    .body {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-height: 0;
        gap: var(--space-3);
        padding: var(--space-4) var(--space-4) max(var(--space-6), env(safe-area-inset-bottom));
        overflow-y: auto;
    }

    .field {
        margin-bottom: 0;
    }

    /* The fields sit side by side when both fit, and stack when they do not. */
    .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-3);
    }

    .row > :global(*) {
        flex: 1 1 12rem;
        min-width: 0;
    }

    .repeat {
        align-items: flex-end;
    }

    .repeat .hint {
        padding-bottom: var(--space-2);
    }

    .static {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin: 0;
        padding: var(--space-2) 0;
        font-size: var(--text-sm);
    }

    .hint {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }
</style>
