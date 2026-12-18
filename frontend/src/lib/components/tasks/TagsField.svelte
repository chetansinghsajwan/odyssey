<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { board } from "#lib/session/current.ts";
    import { findTagByName, suggestTags } from "#lib/tasks/tags.ts";

    let { tagIds = $bindable() }: { tagIds: string[] } = $props();

    /** The text typed in the field. */
    let text = $state("");

    /** True while the field has focus, which is when suggestions show. */
    let isFocused = $state(false);

    /** The message about a tag that could not be created, or null. */
    let message = $state<string | null>(null);

    const selected = $derived(
        tagIds.flatMap((tagId) => {
            const tag = board.tags.find((entry) => entry.id === tagId);

            return tag ? [tag] : [];
        }),
    );
    const suggestions = $derived(suggestTags(board.tags, tagIds, text));

    /** Selects the tag with the typed name, creating it first when it does not exist. */
    async function addTyped() {
        const name = text.trim();
        if (name === "") {
            return;
        }

        message = null;

        const existing = findTagByName(board.tags, name);
        const tag = existing ?? (await board.createTag(name));

        if (!tag) {
            message = board.message ?? "The tag could not be created.";

            return;
        }

        if (!tagIds.includes(tag.id)) {
            tagIds = [...tagIds, tag.id];
        }

        text = "";
    }

    /** Handles Enter and comma to add the typed tag, and Backspace on empty text to drop the last. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Enter" || event.key === ",") {
            event.preventDefault();
            event.stopPropagation();
            void addTyped();

            return;
        }

        if (event.key === "Backspace" && text === "" && tagIds.length > 0) {
            tagIds = tagIds.slice(0, -1);
        }
    }
</script>

<div class="tags-field">
    <div class="input">
        {#each selected as tag (tag.id)}
            <span class="tag" style:--tag-color={tag.color}>
                {tag.name}
                <button
                    class="remove"
                    type="button"
                    aria-label="Remove the tag {tag.name}"
                    onclick={() => (tagIds = tagIds.filter((id) => id !== tag.id))}
                >
                    <X size={11} aria-hidden="true" />
                </button>
            </span>
        {/each}
        <input
            type="text"
            placeholder="Add a tag"
            aria-label="Add a tag"
            bind:value={text}
            {onkeydown}
            onfocus={() => (isFocused = true)}
            onblur={() => (isFocused = false)}
        />
    </div>

    {#if isFocused && suggestions.length > 0}
        <ul class="suggestions" aria-label="Tag suggestions">
            {#each suggestions as tag (tag.id)}
                <li>
                    <!-- mousedown keeps the focus in the input, so the list does not vanish before the click. -->
                    <button
                        type="button"
                        onmousedown={(event) => event.preventDefault()}
                        onclick={() => (tagIds = [...tagIds, tag.id])}
                    >
                        {tag.name}
                    </button>
                </li>
            {/each}
        </ul>
    {/if}

    {#if text.trim() !== "" && !findTagByName(board.tags, text)}
        <span class="hint">Press Enter to create the tag "{text.trim()}".</span>
    {/if}

    {#if message}
        <span class="error" role="alert">{message}</span>
    {/if}
</div>

<style>
    .tags-field {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .input {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.375rem;
        padding: 0.3125rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
    }

    .input:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .input input {
        flex: 1;
        min-width: 6rem;
        padding: 0.125rem 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .input input:focus-visible {
        outline: none;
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

    .remove {
        display: inline-flex;
        padding: 0;
        border: 0;
        background: none;
        color: inherit;
        cursor: pointer;
    }

    .suggestions {
        position: absolute;
        top: 100%;
        left: 0;
        right: 0;
        z-index: 5;
        margin: 0.25rem 0 0;
        padding: 0.25rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        list-style: none;
    }

    .suggestions button {
        width: 100%;
        padding: 0.375rem 0.5rem;
        border: 0;
        border-radius: 6px;
        background: none;
        color: var(--text);
        font-size: var(--text-sm);
        text-align: left;
        cursor: pointer;
    }

    .suggestions button:hover {
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }

    .hint {
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .error {
        color: var(--red);
        font-size: var(--text-xs);
    }
</style>
