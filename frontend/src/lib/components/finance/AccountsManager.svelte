<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { currencyOptions } from "#lib/finance/currencies.ts";
    import { finance } from "#lib/finance/current.ts";
    import { board } from "#lib/session/current.ts";
    import type { AccountKind } from "#lib/finance/types.ts";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import AccountRow from "./AccountRow.svelte";
    import { accountKinds } from "./manage-kinds";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    let name = $state("");
    let kind = $state<AccountKind>("bank");

    /** The currency picked for the new account, or an empty string for the workspace's own. */
    let picked = $state("");
    const currency = $derived(picked || board.currencyCode);
    const currencies = $derived(
        currencyOptions(
            finance.accounts.map((account) => account.currencyCode),
            currency,
            true,
        ),
    );
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    /** Adds an account in the chosen currency, which starts as the workspace's. */
    async function add(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        if (name.trim() === "") {
            message = "Enter a name for the account.";

            return;
        }

        isBusy = true;
        const answer = await finance.createAccount({ name: name.trim(), kind, currencyCode: currency });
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
            <Select options={accountKinds} bind:value={kind} />
        </label>
        <label class="field currency">
            <span>Currency</span>
            <Select options={currencies} value={currency} onchange={(code) => (picked = code)} />
        </label>
        <IconButton icon={Plus} label="Add account" kind="primary" type="submit" disabled={isBusy} />
    </form>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .block {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    h2 {
        margin: 0;
        font-size: var(--text-md);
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
        padding: var(--space-3) var(--space-4);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .add {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: var(--space-2);
    }

    .add .field {
        flex: 1;
        min-width: 9rem;
        margin: 0;
    }

    .add .kind {
        flex: 0 1 11rem;
    }

    .add .currency {
        flex: 0 1 14rem;
    }

    .form-error {
        margin: 0;
    }
</style>
