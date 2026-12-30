<script lang="ts">
    import { ask } from "#lib/confirm/current.ts";
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { finance } from "#lib/finance/current.ts";
    import type { Account, AccountKind } from "#lib/finance/types.ts";
    import Select from "../Select.svelte";
    import { accountKindLabel, accountKinds } from "./manage-kinds";
    import IconButton from "../IconButton.svelte";

    let { account }: { account: Account } = $props();

    let isEditing = $state(false);
    let name = $state("");
    let kind = $state<AccountKind>("bank");
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    /** Starts renaming, with the account's current values in the form. */
    function startEdit() {
        name = account.name;
        kind = account.kind;
        message = null;
        isEditing = true;
    }

    /** Saves the new name and kind, keeping the account's currency. */
    async function save(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        if (name.trim() === "") {
            message = "Enter a name for the account.";

            return;
        }

        isBusy = true;
        const answer = await finance.updateAccount(account.id, {
            name: name.trim(),
            kind,
            currencyCode: account.currencyCode,
        });
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        isEditing = false;
    }

    /** Deletes the account after asking. The server refuses while transactions use it. */
    async function remove() {
        if (!await ask(`Delete the account "${account.name}"?`)) {
            return;
        }

        message = null;
        isBusy = true;

        const answer = await finance.deleteAccount(account.id);
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;
        }
    }
</script>

<li class="row">
    {#if isEditing}
        <form class="edit" onsubmit={save}>
            <label class="field">
                <span>Name</span>
                <input type="text" autocomplete="off" bind:value={name} />
            </label>
            <label class="field">
                <span>Kind</span>
                <Select options={accountKinds} bind:value={kind} />
            </label>
            <IconButton icon={Check} label="Save account" kind="primary" type="submit" disabled={isBusy} />
            <IconButton icon={X} label="Cancel" onclick={() => (isEditing = false)} />
        </form>
    {:else}
        <span class="name">{account.name}</span>
        <span class="kind">{accountKindLabel(account.kind)}</span>
        <span class="muted code">{account.currencyCode}</span>

        <span class="actions">
            <button class="icon-button" type="button" aria-label="Edit {account.name}" onclick={startEdit}>
                <Pencil size={14} aria-hidden="true" />
            </button>
            <button
                class="icon-button"
                type="button"
                aria-label="Delete {account.name}"
                disabled={isBusy}
                onclick={remove}
            >
                <Trash size={14} aria-hidden="true" />
            </button>
        </span>
    {/if}

    {#if message}
        <p class="form-error msg" role="alert">{message}</p>
    {/if}
</li>

<style>
    .row {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-3);
        padding: var(--space-2) var(--space-4);
        border-bottom: 1px solid var(--border);
    }

    .row:last-child {
        border-bottom: 0;
    }

    .name {
        flex: 1;
        font-weight: 600;
        font-size: var(--text-md);
    }

    .kind,
    .muted {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .code {
        min-width: 2.5rem;
    }

    .actions {
        display: flex;
        gap: var(--space-1);
    }

    .edit {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: var(--space-2);
        width: 100%;
    }

    .edit .field {
        flex: 1;
        min-width: 9rem;
        margin: 0;
    }

    .msg {
        width: 100%;
        margin: 0;
        font-size: var(--text-sm);
    }

    @media (max-width: 48rem) {
        .row {
            padding-inline: var(--space-3);
        }
    }
</style>
