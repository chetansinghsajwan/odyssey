<script lang="ts">
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import type { GroupBy, SortBy } from "#lib/tasks/grouping.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import FilterSelect from "../FilterSelect.svelte";
    import FilterToggle from "../FilterToggle.svelte";

    /** The fields the list can group and sort by. */
    const fieldOptions: { value: GroupBy & SortBy; label: string }[] = [
        { value: "status", label: "Status" },
        { value: "priority", label: "Priority" },
        { value: "start", label: "Start date" },
    ];

    const priorityOptions = [
        { value: anyValue, label: "Any" },
        ...priorityOrder.map((priority) => ({
            value: priority,
            label: priorityName(priority),
        })),
    ];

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
    <FilterToggle
        label="Assignee"
        valueText="Me"
        bind:pressed={listState.filter.assigneeMe}
    />
    <FilterSelect label="Priority" bind:value={listState.filter.priority} options={priorityOptions} />
    <FilterSelect label="Tag" bind:value={listState.filter.tagId} options={tagOptions} />
    <FilterSelect label="Project" bind:value={listState.filter.projectId} options={projectChoices} />

    <span class="grow"></span>

    <FilterSelect label="Group by" bind:value={listState.groupBy} options={fieldOptions} />
    <FilterSelect label="Sort by" bind:value={listState.sortBy} options={fieldOptions} />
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
</style>
