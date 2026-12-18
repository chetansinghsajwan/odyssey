<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { finance } from "#lib/finance/current.ts";

    let { tagIds = $bindable() }: { tagIds: string[] } = $props();

    let text = $state("");
    let message = $state<string | null>(null);

    const chosen = $derived(
        tagIds.map((id) => ({
            id,
            name: finance.tags.find((tag) => tag.id === id)?.name ?? "tag",
            color: finance.tags.find((tag) => tag.id === id)?.color,
        })),
    );

    /** Adds the typed tag, creating it through the API when it does not exist yet. */
    async function add() {
        const name = text.trim();
        if (name === "") {
            return;
        }

        message = null;

        const answer = await finance.ensureTag(name);
        if (!answer.ok) {
            message = answer.message;

            return;
        }

        if (!tagIds.includes(answer.data.id)) {
            tagIds = [...tagIds, answer.data.id];
        }

        text = "";
    }

    /** Adds the tag on Enter without submitting the form, and removes the last one on Backspace. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Enter" && !event.ctrlKey && !event.metaKey) {
            event.preventDefault();
            void add();
        }

        if (event.key === "Backspace" && text === "" && tagIds.length > 0) {
            tagIds = tagIds.slice(0, -1);
        }
    }
</script>

<div class="field">
    <label for="tx-tags">Tags</label>

    <div class="box">
        {#each chosen as tag (tag.id)}
            <span class="tag" style:--tag-color={tag.color}>
                {tag.name}
                <button
                    type="button"
                    aria-label="Remove tag {tag.name}"
                    onclick={() => (tagIds = tagIds.filter((id) => id !== tag.id))}
                >
                    <X size={11} aria-hidden="true" />
                </button>
            </span>
        {/each}

        <input
            id="tx-tags"
            type="text"
            list="tx-tag-options"
            autocomplete="off"
            placeholder="Add a tag"
            bind:value={text}
            {onkeydown}
        />

        <datalist id="tx-tag-options">
            {#each finance.tags as tag (tag.id)}
                <option value={tag.name}></option>
            {/each}
        </datalist>
    </div>

    {#if message}
        <p class="problem" role="alert">{message}</p>
    {/if}
</div>

<style>
    .field {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    label {
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .box {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.375rem;
        padding: 0.375rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
    }

    .box:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .tag {
        display: inline-flex;
        align-items: center;
        gap: 0.25rem;
        padding: 0 0.375rem 0 0.5rem;
        border: 1px solid var(--tag-color, var(--purple));
        border-radius: 999px;
        color: var(--tag-color, var(--purple));
        font-size: var(--text-xs);
    }

    .tag button {
        display: inline-flex;
        padding: 0;
        border: 0;
        background: none;
        color: inherit;
        cursor: pointer;
    }

    input {
        flex: 1;
        min-width: 6rem;
        padding: 0.125rem 0;
        border: 0;
        outline: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .problem {
        margin: 0;
        color: var(--red);
        font-size: var(--text-xs);
    }
</style>
