<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import { Combobox } from "bits-ui";
    import { findTagByName, suggestTags } from "#lib/tasks/tags.ts";

    type Tag = { id: string; name: string; color?: string };
    type Created = { ok: true; id: string } | { ok: false; message: string };

    let {
        tags,
        tagIds = $bindable(),
        create,
        label,
    }: {
        tags: Tag[];
        tagIds: string[];
        /** Makes a tag from a name that does not exist yet. */
        create: (name: string) => Promise<Created>;
        /** A visible label. Without one the field is named "Add a tag". */
        label?: string;
    } = $props();

    /** Stands for the "Create" row, so it can travel through the combobox as a value. */
    const createValue = "\u0000create";

    let text = $state("");
    let message = $state<string | null>(null);

    const selected = $derived(
        tagIds.flatMap((tagId) => {
            const tag = tags.find((entry) => entry.id === tagId);

            return tag ? [tag] : [];
        }),
    );
    const matches = $derived(suggestTags(tags, tagIds, text));
    const canCreate = $derived(text.trim() !== "" && !findTagByName(tags, text));

    async function change(values: string[]) {
        const name = text.trim();
        tagIds = values.filter((value) => value !== createValue);
        text = "";

        if (!values.includes(createValue)) {
            return;
        }

        message = null;

        const made = await create(name);
        if (made.ok) {
            tagIds = [...tagIds, made.id];
        } else {
            message = made.message;
        }
    }

    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Backspace" && text === "" && tagIds.length > 0) {
            tagIds = tagIds.slice(0, -1);
        }

        // Enter picks a row. It must not submit the form around the field.
        if (event.key === "Enter" && !event.ctrlKey && !event.metaKey) {
            event.preventDefault();
        }
    }
</script>

<div class="tag-picker">
    {#if label}
        <span class="tag-label" id="tag-picker-label">{label}</span>
    {/if}

    <Combobox.Root
        type="multiple"
        value={tagIds}
        onValueChange={change}
        inputValue={text}
    >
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
            <Combobox.Input
                placeholder="Add a tag"
                aria-label={label ?? "Add a tag"}
                autocomplete="off"
                oninput={(event) => (text = event.currentTarget.value)}
                {onkeydown}
            />
        </div>

        <Combobox.Portal>
            <Combobox.Content class="select-popup" sideOffset={4} align="start">
                <Combobox.Viewport>
                    {#each matches as tag (tag.id)}
                        <Combobox.Item class="select-option" value={tag.id} label={tag.name}>
                            {tag.name}
                        </Combobox.Item>
                    {/each}
                    {#if canCreate}
                        <Combobox.Item class="select-option" value={createValue} label={text.trim()}>
                            Create the tag "{text.trim()}"
                        </Combobox.Item>
                    {/if}
                </Combobox.Viewport>
            </Combobox.Content>
        </Combobox.Portal>
    </Combobox.Root>

    {#if message}
        <span class="error" role="alert">{message}</span>
    {/if}
</div>

<style>
    .tag-picker {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
    }

    .tag-label {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .input {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--bg);
    }

    .input:focus-within {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
    }

    .input :global(input) {
        flex: 1;
        min-width: 6rem;
        padding: var(--space-1) 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
    }

    .input :global(input:focus-visible) {
        outline: none;
    }

    .tag {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: 0 var(--space-1) 0 var(--space-2);
        border: 1px solid var(--tag-color, var(--tag));
        border-radius: 999px;
        color: var(--tag-color, var(--tag));
        font-size: var(--text-sm);
    }

    .remove {
        display: inline-flex;
        padding: 0;
        border: 0;
        background: none;
        color: inherit;
        cursor: pointer;
    }

    .error {
        color: var(--danger);
        font-size: var(--text-sm);
    }
</style>
