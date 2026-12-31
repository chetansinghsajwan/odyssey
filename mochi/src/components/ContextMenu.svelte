<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { DropdownMenu } from "bits-ui";
    import { contextMenu } from "../context-menu/current.ts";
    import type { MenuItem } from "../context-menu/items.ts";

    let {
        onerror,
    }: {
        /** Reports an item that failed, since the menu has already closed and cannot show it. */
        onerror: (message: string, error: unknown) => void;
    } = $props();

    /** A point where the pointer was, which the menu opens beside. */
    const anchor = $derived({
        getBoundingClientRect: () => new DOMRect(contextMenu.x, contextMenu.y, 0, 0),
    });

    /** Runs the item after the menu closes, so a dialog it opens is not behind the menu. */
    async function pick(item: Extract<MenuItem, { type: "item" }>) {
        contextMenu.close();

        try {
            await item.onselect();
        } catch (error) {
            onerror(`the menu item "${item.label}" failed`, error);
        }
    }
</script>

<DropdownMenu.Root open={contextMenu.isOpen} onOpenChange={(open) => !open && contextMenu.close()}>
    <DropdownMenu.Portal>
        <DropdownMenu.Content class="menu" customAnchor={anchor} align="start" side="bottom" collisionPadding={8} loop>
            {#each contextMenu.items as item, index (index)}
                {#if item.type === "separator"}
                    <DropdownMenu.Separator class="menu-separator" />
                {:else if item.type === "heading"}
                    <div class="menu-heading" role="presentation">{item.label}</div>
                {:else}
                    <DropdownMenu.Item class="menu-item {item.danger ? 'danger' : ''}" disabled={item.disabled} onSelect={() => pick(item)}>
                        <span class="menu-mark">
                            {#if item.checked}
                                <Check size={14} aria-hidden="true" />
                            {:else if item.icon}
                                <item.icon size={14} aria-hidden="true" />
                            {/if}
                        </span>
                        {item.label}
                    </DropdownMenu.Item>
                {/if}
            {/each}
        </DropdownMenu.Content>
    </DropdownMenu.Portal>
</DropdownMenu.Root>

<style>
    :global(.menu) {
        z-index: 60;
        display: flex;
        flex-direction: column;
        min-width: 12rem;
        max-width: min(20rem, calc(100vw - 1rem));
        padding: var(--space-1);
        overflow-y: auto;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        outline: none;
    }

    :global(.menu-item) {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-1) var(--space-2);
        border-radius: var(--radius);
        color: var(--text);
        font-size: var(--text-sm);
        cursor: pointer;
        user-select: none;
    }

    :global(.menu-item[data-highlighted]) {
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }

    :global(.menu-item[data-disabled]) {
        color: var(--text-muted);
        cursor: default;
    }

    :global(.menu-item.danger) {
        color: var(--danger);
    }

    :global(.menu-mark) {
        display: inline-flex;
        flex: none;
        width: 1rem;
        color: var(--text-muted);
    }

    :global(.menu-heading) {
        padding: var(--space-1) var(--space-2) var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    :global(.menu-separator) {
        height: 1px;
        margin: var(--space-1) var(--space-1);
        background: var(--border);
    }
</style>
