<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { closePanel } from "#lib/tasks/navigate.ts";
    import IconButton from "../IconButton.svelte";

    let {
        crumb,
        actions,
        aside,
        footer,
        children,
    }: {
        crumb: string;
        actions?: Snippet;
        /** The facts beside the main column. Without it the body is one column. */
        aside?: Snippet;
        footer: Snippet;
        children: Snippet;
    } = $props();
</script>

<!-- The frame inside the task dialog. The dialog keeps its size, so only these parts scroll. -->
<div class="frame">
    <header>
        <span class="crumb">{crumb}</span>
        {@render actions?.()}
        <IconButton icon={X} label="Close the task" hint="Esc" onclick={closePanel} />
    </header>

    <div class="body" class:split={aside !== undefined}>
        <div class="main">
            {@render children()}
        </div>

        {#if aside}
            <aside class="aside">
                {@render aside()}
            </aside>
        {/if}
    </div>

    <footer>
        {@render footer()}
    </footer>
</div>

<style>
    .frame {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    header {
        display: flex;
        flex: none;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1.25rem;
        border-bottom: 1px solid var(--border);
    }

    .crumb {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        color: var(--text-muted);
        font-size: var(--text-xs);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .body {
        display: flex;
        flex: 1;
        min-height: 0;
    }

    .main {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: 1.25rem;
        min-width: 0;
        padding: 1.25rem;
        overflow-y: auto;
    }

    .aside {
        display: flex;
        flex: none;
        flex-direction: column;
        gap: 1rem;
        width: 17rem;
        padding: 1.25rem;
        overflow-y: auto;
        border-left: 1px solid var(--border);
        background: color-mix(in srgb, var(--text) 3%, transparent);
    }

    footer {
        display: flex;
        flex: none;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1.25rem;
        border-top: 1px solid var(--border);
    }

    /* On a narrow screen the facts sit under the main column, and the body scrolls as one. */
    @media (max-width: 48rem) {
        .body.split {
            display: block;
            overflow-y: auto;
        }

        .body.split .main,
        .body.split .aside {
            overflow: visible;
        }

        .aside {
            width: auto;
            border-top: 1px solid var(--border);
            border-left: 0;
        }

        header {
            padding-top: max(0.75rem, env(safe-area-inset-top));
        }

        footer {
            padding-bottom: max(0.75rem, env(safe-area-inset-bottom));
        }
    }
</style>
