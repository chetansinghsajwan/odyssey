<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import X from "@lucide/svelte/icons/x";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { hasFilters, noFilters, type TransactionFilters } from "#lib/finance/transactions.ts";
    import type { TransactionKind } from "#lib/finance/types.ts";

    const kinds: { value: TransactionKind; label: string }[] = [
        { value: "expense", label: "Expenses" },
        { value: "income", label: "Income" },
        { value: "transfer", label: "Transfers" },
    ];

    const accountOptions = $derived([
        { value: "", label: "All accounts" },
        ...finance.accounts.map((account) => ({ value: account.id, label: account.name })),
    ]);
    const categoryOptions = $derived([
        { value: "", label: "All categories" },
        ...finance.categories.map((category) => ({ value: category.id, label: category.name })),
    ]);
    const projectChoices = $derived([
        { value: "", label: "All projects" },
        ...projectOptions(projects.items, { all: true }).slice(1),
    ]);
    const tagOptions = $derived([
        { value: "", label: "Any" },
        ...finance.tags.map((tag) => ({ value: tag.id, label: tag.name })),
    ]);
    const kindOptions = [{ value: "", label: "All" }, ...kinds];

    /** Changes one filter and keeps the others. */
    function set<K extends keyof TransactionFilters>(key: K, value: TransactionFilters[K]) {
        finance.setFilters({ ...finance.filters, [key]: value });
    }
</script>

<div class="filters" class:open={finance.areFiltersOpen} role="search" aria-label="Filter transactions">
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

    <Select
        variant="chip"
        caption="Account"
        options={accountOptions}
        value={finance.filters.accountId}
        onchange={(id) => set("accountId", id)}
    />

    <Select
        variant="chip"
        caption="Category"
        options={categoryOptions}
        value={finance.filters.categoryId}
        onchange={(id) => set("categoryId", id)}
    />

    <Select
        variant="chip"
        caption="Project"
        options={projectChoices}
        value={finance.filters.projectId}
        onchange={(id) => set("projectId", id)}
    />

    <Select
        variant="chip"
        caption="Tag"
        options={tagOptions}
        value={finance.filters.tagId}
        onchange={(id) => set("tagId", id)}
    />

    <Select
        variant="chip"
        caption="Kind"
        options={kindOptions}
        value={finance.filters.kind}
        onchange={(kind) => set("kind", kind as TransactionKind | "")}
    />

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
        gap: var(--space-2);
    }

    /* On a phone the search and filters fold away behind the filters button in the top bar. */
    .filters:not(.open) {
        display: none;
    }

    @media (min-width: 48rem) {
        .filters:not(.open) {
            display: flex;
        }
    }

    .search {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text-muted);
    }

    .search input {
        width: 11rem;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
    }

    .search:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .clear {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border: 0;
        background: none;
        color: var(--text-muted);
        border-radius: var(--radius);
        font-size: var(--text-sm);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    @media (hover: hover) {
        .clear:hover {
            background: color-mix(in srgb, var(--text) 8%, transparent);
            color: var(--text);
        }
    }

    .clear:active {
        background: color-mix(in srgb, var(--text) 16%, transparent);
        transform: scale(0.96);
    }
</style>
