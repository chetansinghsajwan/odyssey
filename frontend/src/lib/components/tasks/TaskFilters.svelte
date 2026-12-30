<script lang="ts">
    import type { Snippet } from "svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import FilterSelect from "./FilterSelect.svelte";
    import FilterToggle from "./FilterToggle.svelte";

    let {
        extra,
    }: {
        /** More controls that fold away with the filters, such as the list's group and sort. */
        extra?: Snippet;
    } = $props();

    const statusOptions = $derived([
        { value: anyValue, label: "Any" },
        ...orderedStatuses(board.statuses).map((status) => ({
            value: status.id,
            label: status.name,
        })),
    ]);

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

<!-- The filters of the board, the list and the Gantt chart. They share one state, so a switch of view keeps them. -->
<div class="task-filters">
    <div class="fields" class:open={listState.areFiltersOpen}>
        <FilterToggle label="Assignee" valueText="Me" bind:pressed={listState.filter.assigneeMe} />
        <FilterSelect label="Status" bind:value={listState.filter.statusId} options={statusOptions} />
        <FilterSelect label="Priority" bind:value={listState.filter.priority} options={priorityOptions} />
        <FilterSelect label="Tag" bind:value={listState.filter.tagId} options={tagOptions} />
        <FilterSelect label="Project" bind:value={listState.filter.projectId} options={projectChoices} />
        {@render extra?.()}
    </div>
</div>

<style>
    /* On a wide screen the chips sit in the toolbar row as if there were no wrapper. */
    .task-filters,
    .fields {
        display: contents;
    }

    /* On a phone the chips fold away behind the filters button in the header. */
    @media (max-width: 48rem) {
        .task-filters {
            display: block;
            flex: 1 1 100%;
        }

        .fields {
            display: none;
            flex-wrap: wrap;
            align-items: center;
            gap: var(--space-2);
        }

        .fields.open {
            display: flex;
        }
    }
</style>
