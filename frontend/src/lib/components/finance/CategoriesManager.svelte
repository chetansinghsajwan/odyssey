<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { finance } from "#lib/finance/current.ts";
    import CategoryManageRow from "./CategoryManageRow.svelte";
    import ColorPicker from "@odyssey/mochi/components/ColorPicker.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";

    let name = $state("");
    let colorIndex = $state(1);
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    /** Adds a category with the chosen color. */
    async function add(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        if (name.trim() === "") {
            message = "Enter a name for the category.";

            return;
        }

        isBusy = true;
        const answer = await finance.createCategory({ name: name.trim(), colorIndex });
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        name = "";
        // Start the next one on the next color, so new categories do not all look alike.
        colorIndex = (colorIndex % 6) + 1;
    }
</script>

<section class="block" aria-labelledby="categories-title">
    <h2 id="categories-title">Categories</h2>

    <ul class="list">
        {#each finance.categories as category (category.id)}
            <CategoryManageRow {category} />
        {:else}
            <li class="empty">No categories yet. Add one such as Groceries or Rent.</li>
        {/each}
    </ul>

    <form class="add" onsubmit={add}>
        <label class="field">
            <span>New category</span>
            <input type="text" autocomplete="off" placeholder="Groceries" bind:value={name} />
        </label>
        <ColorPicker value={colorIndex} onchange={(index) => (colorIndex = index)} />
        <Button icon={Plus} label="Add category" kind="primary" type="submit" disabled={isBusy} />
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
        gap: var(--space-3);
    }

    .add .field {
        flex: 1;
        min-width: 9rem;
        margin: 0;
    }

    .form-error {
        margin: 0;
    }
</style>
