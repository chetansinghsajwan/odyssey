<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import Settings from "@lucide/svelte/icons/settings";
    import { page } from "$app/state";
    import { showTransaction } from "#lib/finance/navigate.ts";

    /** The tabs of the finance area. */
    const tabs = [
        { href: "/finance", label: "Transactions" },
        { href: "/finance/charts", label: "Charts" },
        { href: "/finance/budgets", label: "Budgets" },
    ];

    const path = $derived(page.url.pathname.replace(/\/$/, "") || "/");
    const isManage = $derived(path === "/finance/manage");

    /** Opens the dialog for a new transaction. */
    function addTransaction() {
        void showTransaction({ mode: "new" });
    }
</script>

<header class="bar">
    <h1>Finance</h1>

    <nav class="tabs" aria-label="Finance">
        {#each tabs as tab (tab.href)}
            <a href={tab.href} aria-current={path === tab.href ? "page" : undefined}>
                {tab.label}
            </a>
        {/each}
    </nav>

    <span class="grow"></span>

    <a class="manage" href="/finance/manage" aria-current={isManage ? "page" : undefined}>
        <Settings size={16} aria-hidden="true" />
        Manage
    </a>

    <button class="button" type="button" onclick={addTransaction}>
        <Plus size={16} aria-hidden="true" />
        Add transaction
        <kbd title="Press N to add a transaction">N</kbd>
    </button>
</header>

<style>
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 1rem;
        padding-bottom: 0.875rem;
        border-bottom: 1px solid var(--border);
    }

    h1 {
        margin: 0;
        font-size: var(--text-lg);
    }

    .tabs {
        display: flex;
        gap: 2px;
        margin-left: 0.5rem;
        padding: 2px;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
    }

    .tabs a {
        padding: 0.25rem 0.75rem;
        border-radius: 6px;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .tabs a:hover {
        color: var(--text);
    }

    .tabs a[aria-current="page"] {
        background: var(--accent);
        color: var(--accent-text);
        font-weight: 600;
    }

    .grow {
        flex: 1;
    }

    .manage {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.375rem 0.625rem;
        border-radius: var(--radius);
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .manage:hover,
    .manage[aria-current="page"] {
        color: var(--accent);
    }

    kbd {
        padding: 0 0.3rem;
        border: 1px solid color-mix(in srgb, var(--accent-text) 40%, transparent);
        border-radius: 5px;
        font: inherit;
        font-size: var(--text-2xs);
        font-weight: 500;
        opacity: 0.8;
    }

    @media (max-width: 48rem) {
        kbd {
            display: none;
        }

        .tabs {
            order: 3;
            width: 100%;
            margin-left: 0;
        }

        .tabs a {
            flex: 1;
            text-align: center;
        }
    }
</style>
