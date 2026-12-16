<script lang="ts">
    import type { Assignee } from "#lib/tasks/people.ts";

    let { assignee, size = 24 }: { assignee: Assignee | null; size?: number } = $props();
</script>

{#if assignee}
    <span
        class="avatar"
        class:other={!assignee.isViewer}
        style:width="{size}px"
        style:height="{size}px"
        style:font-size="{Math.round(size * 0.45)}px"
        title={assignee.name}
    >
        <span class="cap">{assignee.initials}</span>
    </span>
{:else}
    <span
        class="avatar empty"
        style:width="{size}px"
        style:height="{size}px"
        title="Unassigned"
        aria-label="Unassigned"
    ></span>
{/if}

<style>
    .avatar {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        border-radius: 999px;
        background: color-mix(in srgb, var(--accent) 22%, transparent);
        color: var(--accent);
        font-weight: 700;
    }

    .avatar.other {
        background: color-mix(in srgb, var(--purple) 22%, transparent);
        color: var(--purple);
    }

    .avatar.empty {
        border: 1px dashed var(--border);
        background: transparent;
    }
</style>
