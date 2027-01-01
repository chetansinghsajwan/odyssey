<script lang="ts" module>
    import { expoInOut } from "svelte/easing";
    import { crossfade, fade } from "svelte/transition";
    import { arrive, ms, quick } from "../motion.ts";

    /**
     * A card that moves to another column leaves one column and arrives in the other, so people
     * see where it went. A card with no match, such as a new or deleted one, fades in or out.
     */
    const [send, receive] = crossfade({
        duration: () => ms(quick),
        easing: expoInOut,
        fallback: (node, _params, isIntro) =>
            isIntro ? arrive(node) : fade(node, { duration: ms(quick), easing: expoInOut }),
    });
</script>

<script lang="ts" generics="T extends { id: string }">
    import type { Snippet } from "svelte";
    import { flip } from "svelte/animate";

    let {
        title,
        items,
        card,
        emptyText = "Nothing here.",
        addText = "Add a card",
        ondrop,
        onadd,
    }: {
        /** The column's name, shown over its cards with their count. */
        title: string;
        /** The cards of the column, in order. */
        items: T[];
        /** Draws one card. */
        card: Snippet<[T]>;
        /** What an empty column says. */
        emptyText?: string;
        /** What the add field says while empty, such as "Add a task". */
        addText?: string;
        /**
         * Takes a card dropped on the column. A card that can be dragged puts its id in the drag
         * data as text/plain. Without it the column is no drop target.
         */
        ondrop?: (id: string) => unknown;
        /**
         * Adds a card with the typed title. It resolves to false when the add failed, and the
         * field gets the title back. Without it the column has no add field.
         */
        onadd?: (title: string) => Promise<boolean>;
    } = $props();

    /** The title typed in the add field. */
    let draft = $state("");

    /** True while a card is dragged over the column. */
    let isDragTarget = $state(false);

    /** Adds a card with the typed title. */
    async function add(event: SubmitEvent) {
        event.preventDefault();

        const trimmed = draft.trim();
        if (trimmed === "" || !onadd) {
            return;
        }

        // The field empties at once, so a second Enter adds nothing.
        draft = "";

        if (!(await onadd(trimmed)) && draft === "") {
            draft = trimmed;
        }
    }

    /** Hands the dropped card's id to the owner. */
    function drop(event: DragEvent) {
        event.preventDefault();
        isDragTarget = false;

        const id = event.dataTransfer?.getData("text/plain");
        if (id) {
            ondrop?.(id);
        }
    }
</script>

<!-- A drop target for dragged cards. A board should offer another way to move a card, such as a
     status menu, so the column needs no keyboard handler of its own. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
    class="column"
    class:drag-target={isDragTarget}
    ondragover={ondrop &&
        ((event) => {
            event.preventDefault();
            isDragTarget = true;
        })}
    ondragleave={() => (isDragTarget = false)}
    ondrop={ondrop && drop}
>
    <h2 class="column-title">
        {title}
        <span class="column-count">{items.length}</span>
    </h2>

    {#if items.length === 0}
        <p class="column-empty">{emptyText}</p>
    {/if}

    <div class="column-cards">
        {#each items as item (item.id)}
            <div class="card-slot" animate:flip={{ duration: ms(quick) }} in:receive={{ key: item.id }} out:send={{ key: item.id }}>
                {@render card(item)}
            </div>
        {/each}
    </div>

    {#if onadd}
        <form class="column-add" onsubmit={add}>
            <input type="text" placeholder={addText} aria-label="{addText} to {title}" bind:value={draft} />
        </form>
    {/if}
</div>

<style>
    /* On a phone a column fills the board's width and scrolls its own cards. */
    .column {
        display: flex;
        flex: 0 0 100%;
        flex-direction: column;
        min-height: 0;
        overflow-y: auto;
        scroll-snap-align: start;
        scroll-snap-stop: always;
        transition: flex-basis var(--motion);
    }

    @media (min-width: 48rem) {
        .column {
            display: block;
            flex: 1 0 var(--column-width, 18rem);
            overflow-y: visible;
        }
    }

    /* The bar over the title belongs to the sticky title, so the two stay together while scrolling. */
    .column-title {
        display: flex;
        justify-content: space-between;
        position: sticky;
        top: 0;
        z-index: 1;
        margin: 0;
        padding: var(--space-3) 0;
        border-top: 2px solid var(--text);
        background: var(--bg);
        font-size: var(--text-md);
        transition: border-color var(--motion);
    }

    .drag-target .column-title {
        border-color: var(--now);
    }

    .column-count {
        color: var(--text-muted);
        font-weight: 400;
    }

    .column-empty {
        margin: 0 0 var(--space-3);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .column-cards {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }

    .column-add input {
        width: 100%;
        padding: var(--space-2);
        border: 1px dashed var(--border);
        border-radius: var(--radius);
        background: transparent;
        color: var(--text);
    }

    /* The focus border takes the place of the dashed one, so the field does not get a second outline. */
    .column-add input:focus-visible {
        border-style: solid;
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }
</style>
