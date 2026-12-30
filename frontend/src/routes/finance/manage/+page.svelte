<script lang="ts">
    import AccountsManager from "#lib/components/finance/AccountsManager.svelte";
    import CategoriesManager from "#lib/components/finance/CategoriesManager.svelte";
</script>

<div class="manage">
    <AccountsManager />
    <CategoriesManager />
</div>

<style>
    /* Two columns when both fit at 22rem, else one. The max() keeps it from ever making a third. */
    .manage {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(max(min(100%, 22rem), (100% - var(--space-6)) / 2), 1fr));
        gap: var(--space-6);
        align-items: start;
    }
</style>
