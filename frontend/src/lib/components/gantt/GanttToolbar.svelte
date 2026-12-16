<script lang="ts">
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { zooms } from "#lib/gantt/scale.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import Segmented from "../Segmented.svelte";
    import FilterSelect from "../tasks/FilterSelect.svelte";
    import FilterToggle from "../tasks/FilterToggle.svelte";

    let { ontoday }: { ontoday: () => void } = $props();

    const statusOptions = $derived([
        { value: anyValue, label: "Any" },
        ...orderedStatuses(board.statuses).map((status) => ({
            value: status.id,
            label: status.name,
        })),
    ]);

    const tagOptions = $derived([
        { value: anyValue, label: "Any" },
        ...board.tags.map((tag) => ({ value: tag.id, label: tag.name })),
    ]);

    const projectChoices = $derived([
        { value: anyValue, label: "Any" },
        ...projectOptions(projects.items, { all: true }).slice(1),
    ]);
</script>

<div class="filters">
    <FilterToggle label="Assignee" valueText="Me" bind:pressed={ganttState.filter.assigneeMe} />
    <FilterSelect label="Status" bind:value={ganttState.filter.statusId} options={statusOptions} />
    <FilterSelect label="Tag" bind:value={ganttState.filter.tagId} options={tagOptions} />
    <FilterSelect label="Project" bind:value={ganttState.filter.projectId} options={projectChoices} />

    <span class="grow"></span>

    <button class="button button-quiet today" type="button" onclick={ontoday}>Today</button>

    <Segmented
        tone="soft"
        options={zooms}
        value={ganttState.zoom}
        label="Zoom"
        onchange={(zoom) => (ganttState.zoom = zoom)}
    />
</div>

<style>
    .filters {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
        margin-bottom: 0.75rem;
    }

    .grow {
        flex: 1;
    }

    .today {
        padding: 0.3125rem 0.625rem;
        font-size: var(--text-sm);
        font-weight: 500;
    }
</style>
