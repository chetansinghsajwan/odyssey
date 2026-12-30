<script lang="ts">
    import { ask } from "#lib/confirm/current.ts";
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { categoryColor } from "#lib/finance/category-color.ts";
    import { finance } from "#lib/finance/current.ts";
    import type { Category } from "#lib/finance/types.ts";
    import CategoryBadge from "./CategoryBadge.svelte";
    import ColorPicker from "./ColorPicker.svelte";
    import IconButton from "../IconButton.svelte";

    let { category }: { category: Category } = $props();

    let isEditing = $state(false);
    let name = $state("");
    let colorIndex = $state(1);
    let message = $state<string | null>(null);
    let isBusy = $state(false);

    /** Starts editing, with the category's current values in the form. */
    function startEdit() {
        name = category.name;
        colorIndex = category.colorIndex;
        message = null;
        isEditing = true;
    }

    /** Saves the new name and color. */
    async function save(event: SubmitEvent) {
        event.preventDefault();
        message = null;

        if (name.trim() === "") {
            message = "Enter a name for the category.";

            return;
        }

        isBusy = true;
        const answer = await finance.updateCategory(category.id, { name: name.trim(), colorIndex });
        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        isEditing = false;
    }

    /** Deletes the category after saying what happens to its transactions. */
    async function remove() {
        const warning = `Delete the category "${category.name}"? Its transactions become uncategorized and its budget is removed.`;

        if (!await ask(warning)) {
            return;
        }

        message = null;
        isBusy = true;

        const answer = await finance.deleteCategory(category.id);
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
            <ColorPicker value={colorIndex} onchange={(index) => (colorIndex = index)} />
            <IconButton icon={Check} label="Save category" kind="primary" type="submit" disabled={isBusy} />
            <IconButton icon={X} label="Cancel" onclick={() => (isEditing = false)} />
        </form>
    {:else}
        <CategoryBadge name={category.name} color={categoryColor(category.colorIndex)} size={28} />
        <span class="name">{category.name}</span>

        <span class="actions">
            <button
                class="icon-button"
                type="button"
                aria-label="Edit {category.name}"
                onclick={startEdit}
            >
                <Pencil size={14} aria-hidden="true" />
            </button>
            <button
                class="icon-button"
                type="button"
                aria-label="Delete {category.name}"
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

    .actions {
        display: flex;
        gap: var(--space-1);
    }

    .edit {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: var(--space-2) var(--space-3);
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
