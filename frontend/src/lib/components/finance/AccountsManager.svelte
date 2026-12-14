<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { finance } from "#lib/finance/current.ts";
    import type { AccountKind } from "#lib/finance/types.ts";
    import AccountRow from "./AccountRow.svelte";
    import { accountKinds } from "./manage-kinds";

    let name = $state("");
    let kind = $state<AccountKind>("bank");
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    /** Adds an account in rupees, the only currency the app shows. */
    async function add(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        if (name.trim() === "") {
            message = "Enter a name for the account.";

            return;
        }

        isBusy = true;
        const answer = await finance.createAccount({ name: name.trim(), kind, currencyCode: "INR" });
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        name = "";
    }
</script>

<section class="block" aria-labelledby="accounts-title">
    <h2 id="accounts-title">Accounts</h2>

    <ul class="list">
        {#each finance.accounts as account (account.id)}
            <AccountRow {account} />
        {:else}
            <li class="empty">No accounts yet. Add the places you keep money.</li>
        {/each}
    </ul>

    <form class="add" onsubmit={add}>
        <label class="field">
            <span>New account</span>
            <input type="text" autocomplete="off" placeholder="HDFC Savings" bind:value={name} />
        </label>
        <label class="field kind">
            <span>Kind</span>
            <select bind:value={kind}>
                {#each accountKinds as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                {/each}
            </select>
        </label>
        <button class="button" type="submit" disabled={isBusy}>
            <Plus size={14} aria-hidden="true" />
            Add account
        </button>
    </form>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .block {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
    }

    h2 {
        margin: 0;
        font-size: var(--text-base);
    }

    .list {
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        list-style: none;
    }

    .empty {
        padding: 0.75rem 1rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .add {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: 0.5rem;
    }

    .add .field {
        flex: 1;
        min-width: 9rem;
        margin: 0;
    }

    .add .kind {
        flex: 0 1 11rem;
    }

    .form-error {
        margin: 0;
    }
</style>
