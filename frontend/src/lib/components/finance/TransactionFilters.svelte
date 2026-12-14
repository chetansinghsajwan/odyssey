<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import X from "@lucide/svelte/icons/x";
    import { finance } from "#lib/finance/current.ts";
    import { hasFilters, noFilters, type TransactionFilters } from "#lib/finance/transactions.ts";
    import type { TransactionKind } from "#lib/finance/types.ts";

    const kinds: { value: TransactionKind; label: string }[] = [
        { value: "expense", label: "Expenses" },
        { value: "income", label: "Income" },
        { value: "transfer", label: "Transfers" },
    ];

    /** Changes one filter and keeps the others. */
    function set<K extends keyof TransactionFilters>(key: K, value: TransactionFilters[K]) {
        finance.setFilters({ ...finance.filters, [key]: value });
    }
</script>

<div class="filters" role="search" aria-label="Filter transactions">
    <label class="search">
        <Search size={14} aria-hidden="true" />
        <input
            type="search"
            placeholder="Search payee or note"
            aria-label="Search payee or note"
            value={finance.filters.search}
            oninput={(event) => set("search", event.currentTarget.value)}
        />
    </label>

    <label class="chip">
        <span>Account</span>
        <select
            value={finance.filters.accountId}
            onchange={(event) => set("accountId", event.currentTarget.value)}
        >
            <option value="">All accounts</option>
            {#each finance.accounts as account (account.id)}
                <option value={account.id}>{account.name}</option>
            {/each}
        </select>
    </label>

    <label class="chip">
        <span>Category</span>
        <select
            value={finance.filters.categoryId}
            onchange={(event) => set("categoryId", event.currentTarget.value)}
        >
            <option value="">All categories</option>
            {#each finance.categories as category (category.id)}
                <option value={category.id}>{category.name}</option>
            {/each}
        </select>
    </label>

    <label class="chip">
        <span>Tag</span>
        <select
            value={finance.filters.tagId}
            onchange={(event) => set("tagId", event.currentTarget.value)}
        >
            <option value="">Any</option>
            {#each finance.tags as tag (tag.id)}
                <option value={tag.id}>{tag.name}</option>
            {/each}
        </select>
    </label>

    <label class="chip">
        <span>Kind</span>
        <select
            value={finance.filters.kind}
            onchange={(event) => set("kind", event.currentTarget.value as TransactionKind | "")}
        >
            <option value="">All</option>
            {#each kinds as kind (kind.value)}
                <option value={kind.value}>{kind.label}</option>
            {/each}
        </select>
    </label>

    {#if hasFilters(finance.filters)}
        <button class="clear" type="button" onclick={() => finance.setFilters({ ...noFilters })}>
            <X size={13} aria-hidden="true" />
            Clear
        </button>
    {/if}
</div>

<style>
    .filters {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
    }

    .search {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text-muted);
    }

    .search input {
        width: 11rem;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .search:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .chip {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.5rem 0.25rem 0.75rem;
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .chip select {
        max-width: 9rem;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-xs);
        font-weight: 600;
    }

    .clear {
        display: inline-flex;
        align-items: center;
        gap: 0.25rem;
        padding: 0.25rem 0.5rem;
        border: 0;
        background: none;
        color: var(--text-muted);
        font-size: var(--text-xs);
        cursor: pointer;
    }

    .clear:hover {
        color: var(--text);
    }
</style>
