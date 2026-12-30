<script lang="ts">
    import { projectColor } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { projectPath } from "#lib/projects/tree.ts";

    let { projectId }: { projectId: string | undefined } = $props();

    const project = $derived(projectId ? projects.byId.get(projectId) : undefined);
    const path = $derived(project ? projectPath(project, projects.byId) : "");
</script>

{#if project}
    <span class="badge">
        <i class="dot" style:background={projectColor(project.colorIndex)} aria-hidden="true"></i>
        {path}
    </span>
{/if}

<style>
    .badge {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        max-width: 100%;
        padding: 0 var(--space-2);
        border: 1px solid var(--border);
        border-radius: 999px;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .dot {
        flex: none;
        width: 0.5rem;
        height: 0.5rem;
        border-radius: 50%;
    }
</style>
