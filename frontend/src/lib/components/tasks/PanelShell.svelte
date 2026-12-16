<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { closePanel } from "#lib/tasks/navigate.ts";
    import IconButton from "../IconButton.svelte";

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
        <IconButton icon={X} label="Close the task" hint="Esc" onclick={closePanel} />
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
        top: 4.25rem;
        width: 28.75rem;
        max-height: calc(100dvh - 5.25rem);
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
