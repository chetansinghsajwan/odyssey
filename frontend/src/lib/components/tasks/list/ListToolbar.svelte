<script lang="ts">
    import type { GroupBy, SortBy } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import FilterSelect from "../FilterSelect.svelte";
    import TaskFilters from "../TaskFilters.svelte";

    /** The fields the list can group and sort by. */
    const fieldOptions: { value: GroupBy & SortBy; label: string }[] = [
        { value: "status", label: "Status" },
        { value: "priority", label: "Priority" },
        { value: "start", label: "Start date" },
    ];
</script>

<div class="filters">
    <TaskFilters />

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
