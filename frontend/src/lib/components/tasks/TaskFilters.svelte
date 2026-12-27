<script lang="ts">
    import type { Snippet } from "svelte";
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import SlidersHorizontal from "@lucide/svelte/icons/sliders-horizontal";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import ViewSelect from "./ViewSelect.svelte";
    import FilterSelect from "./FilterSelect.svelte";
    import FilterToggle from "./FilterToggle.svelte";

    let {
        toggleLabel = "Filters",
        extra,
    }: {
        /** The name on the button that folds the controls on a phone. */
        toggleLabel?: string;
        /** More controls that fold away with the filters, such as the list's group and sort. */
        extra?: Snippet;
    } = $props();

    /** True while the filters are unfolded on a phone, where they start folded. */
    let open = $state(false);

    /** How many filters are on, so a folded group still shows that the list is narrowed. */
    const activeCount = $derived(
        [
            listState.filter.assigneeMe,
            listState.filter.statusId !== anyValue,
            listState.filter.priority !== anyValue,
            listState.filter.tagId !== anyValue,
            listState.filter.projectId !== anyValue,
        ].filter(Boolean).length,
    );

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
  <div class="phone-bar">
    <div class="view-select"><ViewSelect /></div>
    <button class="filters-toggle quiet" type="button" aria-expanded={open} onclick={() => (open = !open)}>
        <SlidersHorizontal size={16} aria-hidden="true" />
        {toggleLabel}
        {#if activeCount > 0}
            <b>{activeCount}</b>
        {/if}
        <ChevronDown class="chevron" size={16} aria-hidden="true" />
    </button>
  </div>

    <div class="fields" class:open>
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

    .view-select,
    .filters-toggle {
        display: none;
    }

    /* On a phone the chips fold into one button, so they do not fill the screen. */
    @media (max-width: 48rem) {
        .task-filters {
            display: block;
            flex: 1 1 100%;
        }

        /* The view dropdown and the filters button share one row. */
        .phone-bar {
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .view-select {
            display: block;
            flex: 1;
            min-width: 0;
        }

        .view-select :global(.select) {
            width: 100%;
        }

        .filters-toggle {
            display: inline-flex;
            flex: none;
            align-items: center;
            gap: 0.375rem;
            font-size: var(--text-sm);
        }

        .filters-toggle b {
            min-width: 1.25rem;
            padding: 0 0.3125rem;
            border-radius: 999px;
            background: var(--accent);
            color: var(--accent-text);
            font-size: var(--text-xs);
            text-align: center;
        }

        .filters-toggle :global(.chevron) {
            transition: transform var(--motion);
        }

        .filters-toggle[aria-expanded="true"] :global(.chevron) {
            transform: rotate(180deg);
        }

        .fields {
            display: none;
            flex-wrap: wrap;
            align-items: center;
            gap: 0.5rem;
            margin-top: 0.5rem;
        }

        .fields.open {
            display: flex;
        }
    }
</style>
