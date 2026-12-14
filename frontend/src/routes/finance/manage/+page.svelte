<script lang="ts">
    import AccountsManager from "#lib/components/finance/AccountsManager.svelte";
    import CategoriesManager from "#lib/components/finance/CategoriesManager.svelte";
</script>

<div class="manage">
    <AccountsManager />
    <CategoriesManager />
</div>

<style>
    .manage {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 1.5rem;
        align-items: start;
    }

    @media (max-width: 64rem) {
        .manage {
            grid-template-columns: minmax(0, 1fr);
        }
    }
</style>
