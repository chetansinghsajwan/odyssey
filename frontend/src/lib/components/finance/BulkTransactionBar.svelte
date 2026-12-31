<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Trash from "@lucide/svelte/icons/trash";
    import { tick } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import type { BulkTransactionChanges } from "#lib/finance/types.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { transactionSelection } from "#lib/selection/current.ts";
    import BulkBar from "@odyssey/mochi/components/BulkBar.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    const choose = { value: "", label: "Choose" };

    const categoryOptions = $derived([
        choose,
        { value: "none", label: "No category" },
        ...finance.categories.map((category) => ({ value: category.id, label: category.name })),
    ]);
    const accountOptions = $derived([
        choose,
        ...finance.accounts.map((account) => ({ value: account.id, label: account.name })),
    ]);
    const projectChoices = $derived([
        choose,
        { value: "none", label: "No project" },
        ...projectOptions(projects.items).slice(1),
    ]);
    const tagOptions = $derived([choose, ...finance.tags.map((tag) => ({ value: tag.id, label: tag.name }))]);

    let message = $state<string | null>(null);
    let isBusy = $state(false);
    let isConfirmingDelete = $state(false);

    let category = $state("");
    let account = $state("");
    let project = $state("");
    let addTag = $state("");
    let removeTag = $state("");

    const count = $derived(transactionSelection.size);

    /** Applies a choice from a dropdown to the picked transactions, then puts the dropdown back to "Choose". */
    async function pick(value: string, changes: BulkTransactionChanges, reset: () => void) {
        if (value === "") {
            return;
        }

        isBusy = true;
        message = null;

        const applying = finance.bulkUpdateTransactions([...transactionSelection.ids], changes);

        // Wait for the dropdown to show the choice first, or setting it back changes nothing on screen.
        await tick();
        reset();

        const answer = await applying;

        message = answer.ok
            ? `Changed ${answer.data.length} ${answer.data.length === 1 ? "transaction" : "transactions"}.`
            : answer.message;
        isBusy = false;
    }

    /** Removes the picked transactions with their receipts. */
    async function remove() {
        isBusy = true;
        message = null;

        const answer = await finance.bulkDeleteTransactions([...transactionSelection.ids]);

        isBusy = false;
        isConfirmingDelete = false;

        if (answer.ok) {
            transactionSelection.clear();
        } else {
            message = answer.message;
        }
    }
</script>

<BulkBar {count} noun="transaction" {message} onclear={() => transactionSelection.clear()}>
    {#if isConfirmingDelete}
        <span>Delete {count} {count === 1 ? "transaction" : "transactions"} and their receipts?</span>
        <IconButton icon={Check} label="Delete {count} {count === 1 ? 'transaction' : 'transactions'}" kind="danger" disabled={isBusy} onclick={remove} />
        <IconButton icon={X} label="Cancel" onclick={() => (isConfirmingDelete = false)} />
    {:else}
        <Select
            variant="chip"
            caption="Category"
            options={categoryOptions}
            bind:value={category}
            onchange={(value) =>
                pick(value, value === "none" ? { clearCategory: true } : { categoryId: value }, () => (category = ""))}
        />
        <Select
            variant="chip"
            caption="Account"
            options={accountOptions}
            bind:value={account}
            onchange={(value) => pick(value, { accountId: value }, () => (account = ""))}
        />
        <Select
            variant="chip"
            caption="Project"
            options={projectChoices}
            bind:value={project}
            onchange={(value) =>
                pick(value, value === "none" ? { clearProject: true } : { projectId: value }, () => (project = ""))}
        />
        <Select
            variant="chip"
            caption="Add tag"
            options={tagOptions}
            bind:value={addTag}
            onchange={(value) => pick(value, { addTagIds: [value] }, () => (addTag = ""))}
        />
        <Select
            variant="chip"
            caption="Remove tag"
            options={tagOptions}
            bind:value={removeTag}
            onchange={(value) => pick(value, { removeTagIds: [value] }, () => (removeTag = ""))}
        />
        <IconButton icon={Trash} label="Delete the selected transactions" kind="danger" disabled={isBusy} onclick={() => (isConfirmingDelete = true)} />
    {/if}
</BulkBar>
