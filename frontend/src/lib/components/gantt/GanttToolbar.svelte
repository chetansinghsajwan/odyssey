<script lang="ts">
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { zooms } from "#lib/gantt/scale.ts";
    import Segmented from "../Segmented.svelte";
    import TaskFilters from "../tasks/TaskFilters.svelte";

    let { ontoday }: { ontoday: () => void } = $props();
</script>

<div class="filters">
    <TaskFilters />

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
