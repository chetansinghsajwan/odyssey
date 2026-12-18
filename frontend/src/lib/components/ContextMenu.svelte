<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { tick } from "svelte";
    import { contextMenu } from "#lib/context-menu/current.ts";
    import type { MenuItem } from "#lib/context-menu/items.ts";
    import { log } from "#lib/log/current.ts";

    /** The space kept between the menu and the window's edge, in pixels. */
    const edge = 8;

    let menu = $state<HTMLDivElement>();

    // Once the menu has its items, it is placed at the pointer, shifted to stay inside the window,
    // and takes the focus so the arrow keys work.
    $effect(() => {
        if (!contextMenu.isOpen) {
            return;
        }

        const { x, y } = contextMenu;

        void tick().then(() => {
            if (!menu) {
                return;
            }

            menu.style.left = `${Math.max(edge, Math.min(x, window.innerWidth - menu.offsetWidth - edge))}px`;
            menu.style.top = `${Math.max(edge, Math.min(y, window.innerHeight - menu.offsetHeight - edge))}px`;
            menu.querySelector<HTMLElement>("button:not(:disabled)")?.focus();
        });
    });

    // A scroll anywhere, a resize or a lost window focus would leave the menu pointing at nothing.
    $effect(() => {
        if (!contextMenu.isOpen) {
            return;
        }

        const close = () => contextMenu.close();

        window.addEventListener("scroll", close, true);
        window.addEventListener("resize", close);
        window.addEventListener("blur", close);

        return () => {
            window.removeEventListener("scroll", close, true);
            window.removeEventListener("resize", close);
            window.removeEventListener("blur", close);
        };
    });

    /** Closes the menu on a press outside it. */
    function onpointerdown(event: PointerEvent) {
        if (contextMenu.isOpen && !menu?.contains(event.target as Node)) {
            contextMenu.close();
        }
    }

    /** Escape closes the menu. */
    function onkeydown(event: KeyboardEvent) {
        if (contextMenu.isOpen && event.key === "Escape") {
            event.preventDefault();
            contextMenu.close();
        }
    }

    /** Arrow keys move between the items, and Tab closes the menu. */
    function onmenukeydown(event: KeyboardEvent) {
        if (event.key === "Tab") {
            contextMenu.close();

            return;
        }

        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") {
            return;
        }

        event.preventDefault();

        const buttons = [...(menu?.querySelectorAll<HTMLElement>("button:not(:disabled)") ?? [])];
        const step = event.key === "ArrowDown" ? 1 : -1;
        const next = (buttons.indexOf(document.activeElement as HTMLElement) + step + buttons.length) % buttons.length;

        buttons[next]?.focus();
    }

    /** Closes the menu and then runs the item, so a dialog or a confirm it opens is not behind the menu. */
    async function pick(item: Extract<MenuItem, { type: "item" }>) {
        contextMenu.close();

        try {
            await item.onselect();
        } catch (error) {
            log.error(`the menu item "${item.label}" failed`, error);
        }
    }
</script>

<svelte:window {onpointerdown} {onkeydown} />

{#if contextMenu.isOpen}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="menu" role="menu" tabindex="-1" bind:this={menu} onkeydown={onmenukeydown} oncontextmenu={(event) => event.preventDefault()}>
        {#each contextMenu.items as item, index (index)}
            {#if item.type === "separator"}
                <div class="separator" role="separator"></div>
            {:else if item.type === "heading"}
                <div class="heading" role="presentation">{item.label}</div>
            {:else}
                <button
                    class="item"
                    class:danger={item.danger}
                    type="button"
                    role={item.checked === undefined ? "menuitem" : "menuitemcheckbox"}
                    aria-checked={item.checked}
                    disabled={item.disabled}
                    onclick={() => pick(item)}
                >
                    <span class="mark">
                        {#if item.checked}
                            <Check size={14} aria-hidden="true" />
                        {:else if item.icon}
                            <item.icon size={14} aria-hidden="true" />
                        {/if}
                    </span>
                    {item.label}
                </button>
            {/if}
        {/each}
    </div>
{/if}

<style>
    .menu {
        position: fixed;
        z-index: 60;
        display: flex;
        flex-direction: column;
        min-width: 12rem;
        max-width: min(20rem, calc(100vw - 1rem));
        max-height: calc(100dvh - 1rem);
        padding: 0.25rem;
        overflow-y: auto;
        scrollbar-width: none;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        outline: none;
    }

    .item {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.375rem 0.5rem;
        border: 0;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
        text-align: left;
        cursor: pointer;
    }

    .item:hover:not(:disabled),
    .item:focus-visible {
        background: color-mix(in srgb, var(--text) 8%, transparent);
        outline: none;
    }

    .item:disabled {
        color: var(--text-muted);
        cursor: default;
    }

    .item.danger {
        color: var(--red);
    }

    .mark {
        display: inline-flex;
        flex: none;
        width: 1rem;
        color: var(--text-muted);
    }

    .heading {
        padding: 0.375rem 0.5rem 0.125rem;
        color: var(--text-muted);
        font-size: var(--text-xs);
        font-weight: 600;
    }

    .separator {
        height: 1px;
        margin: 0.25rem 0.125rem;
        background: var(--border);
    }
</style>
