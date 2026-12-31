<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
    import Trash2 from "@lucide/svelte/icons/trash-2";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import TagChip from "#lib/components/tasks/TagChip.svelte";
    import type { Tag } from "#lib/board/board.svelte.ts";
    import { board } from "#lib/session/current.ts";

    /** The color the picker shows for a tag that has none, which is close to the default tag color. */
    const defaultPickerColor = "#6a4fb3";

    /** Counts the tasks that carry a tag. */
    function taskCount(tag: Tag): number {
        return board.tasks.filter((task) => task.tagIds.includes(tag.id)).length;
    }

    /** Saves a new name when the field loses focus with a changed, non-empty value. */
    async function rename(tag: Tag, event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const name = input.value.trim();

        if (name === "" || name === tag.name) {
            input.value = tag.name;

            return;
        }

        const saved = await board.updateTag(tag.id, { name, color: tag.color });
        if (!saved) {
            input.value = tag.name;
        }
    }

    /** Saves the color picked in the color field. */
    async function recolor(tag: Tag, event: Event) {
        const color = (event.currentTarget as HTMLInputElement).value;

        await board.updateTag(tag.id, { name: tag.name, color });
    }

    /** Takes the tag back to the default tag color. */
    async function resetColor(tag: Tag) {
        await board.updateTag(tag.id, { name: tag.name });
    }

    /** Deletes a tag after asking, since it also leaves every task that carries it. */
    async function remove(tag: Tag) {
        const count = taskCount(tag);
        const question = `Delete the tag "${tag.name}"? It will be removed from ${count} ${count === 1 ? "task" : "tasks"}.`;

        if (await ask(question)) {
            await board.deleteTag(tag.id);
        }
    }
</script>

<svelte:head>
    <title>Tags - Odyssey</title>
</svelte:head>

<PageHeader title="Tags" />

{#if board.state === "loading" || board.state === "idle"}
    <Skeleton label="Loading the tags" />
{:else if board.state === "failed"}
    <LoadError message={board.message} retry={() => board.load()} />
{:else if board.tags.length === 0}
    <p class="empty">No tags yet. Type #name in a task title to make one.</p>
{:else}
    <ul class="tags">
        {#each board.tags as tag (tag.id)}
            <li class="row">
                <span class="preview"><TagChip name={tag.name} color={tag.color} /></span>

                <input
                    class="name"
                    type="text"
                    value={tag.name}
                    maxlength="100"
                    aria-label="Name of the tag {tag.name}"
                    onchange={(event) => rename(tag, event)}
                />

                <input
                    class="color"
                    type="color"
                    value={tag.color ?? defaultPickerColor}
                    aria-label="Color of the tag {tag.name}"
                    onchange={(event) => recolor(tag, event)}
                />

                <span class="count">{taskCount(tag)} {taskCount(tag) === 1 ? "task" : "tasks"}</span>

                <IconButton
                    icon={RotateCcw}
                    label="Use the default color for {tag.name}"
                    disabled={tag.color === undefined}
                    onclick={() => resetColor(tag)}
                />
                <IconButton icon={Trash2} label="Delete {tag.name}" kind="danger" onclick={() => remove(tag)} />
            </li>
        {/each}
    </ul>
{/if}

{#if board.message && board.state !== "failed"}
    <p class="form-error" role="alert">{board.message}</p>
{/if}

<style>
    .tags {
        display: flex;
        flex-direction: column;
        max-width: 40rem;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .row {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 2.5rem auto auto;
        align-items: center;
        gap: var(--space-3);
        padding: var(--space-2) 0;
    }

    /* A phone leaves out the preview and the count. */
    .preview,
    .count {
        display: none;
    }

    .preview {
        min-width: 0;
        overflow: hidden;
    }

    .name {
        min-width: 0;
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
    }

    .color {
        width: 2.5rem;
        height: 2rem;
        padding: 0;
        border: 0;
        background: none;
        cursor: pointer;
    }

    .count {
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
    }

    .empty {
        padding: var(--space-6);
        border: 1px dashed var(--border);
        border-radius: var(--radius-large);
        color: var(--text-muted);
        text-align: center;
    }

    @media (min-width: 48rem) {
        .row {
            grid-template-columns: 9rem minmax(0, 1fr) 2.5rem 5rem auto auto;
            border-bottom: 1px solid var(--border);
        }

        .preview {
            display: flex;
        }

        .count {
            display: block;
        }
    }
</style>
