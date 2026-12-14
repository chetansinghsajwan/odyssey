<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { closePanel } from "#lib/tasks/navigate.ts";

    let {
        crumb,
        isEditing = false,
        actions,
        footer,
        children,
    }: {
        crumb: string;
        isEditing?: boolean;
        actions?: Snippet;
        footer: Snippet;
        children: Snippet;
    } = $props();
</script>

<!-- The global .panel class makes this a full-screen sheet on phones; the rest is local. -->
<aside class="panel shell" class:editing={isEditing} aria-label={isEditing ? "Edit task" : "Task details"}>
    <header>
        <span class="crumb">{crumb}</span>
        {@render actions?.()}
        <button class="close" type="button" aria-label="Close the task" title="Close (Esc)" onclick={closePanel}>
            <X size={16} aria-hidden="true" />
        </button>
    </header>

    <div class="body">
        {@render children()}
    </div>

    <footer>
        {@render footer()}
    </footer>
</aside>

<style>
    .shell {
        display: flex;
        flex: 0 0 28.75rem;
        flex-direction: column;
        position: sticky;
        top: 0;
        width: 28.75rem;
        max-height: calc(100dvh - 2rem);
        padding: 0;
        overflow: hidden;
    }

    .shell.editing {
        border-color: var(--accent);
    }

    header {
        display: flex;
        flex: none;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1rem;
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

    .close {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 1.875rem;
        height: 1.875rem;
        padding: 0;
        border: 1px solid transparent;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
    }

    .close:hover {
        border-color: var(--border);
        color: var(--text);
    }

    .body {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: 1rem;
        min-height: 0;
        padding: 1rem;
        overflow-y: auto;
    }

    footer {
        display: flex;
        flex: none;
        align-items: center;
        gap: 0.5rem;
        padding: 0.75rem 1rem;
        border-top: 1px solid var(--border);
    }

    @media (pointer: coarse) {
        .close {
            width: 2.5rem;
            height: 2.5rem;
        }
    }

    @media (max-width: 48rem) {
        .shell {
            position: fixed;
            width: auto;
            max-height: none;
        }

        header {
            padding-top: max(0.75rem, env(safe-area-inset-top));
        }

        footer {
            padding-bottom: max(0.75rem, env(safe-area-inset-bottom));
        }
    }
</style>
