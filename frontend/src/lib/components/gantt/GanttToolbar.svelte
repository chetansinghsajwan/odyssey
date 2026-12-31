<script lang="ts">
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { zooms } from "#lib/gantt/scale.ts";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import TaskFilters from "../tasks/TaskFilters.svelte";

    let { ontoday }: { ontoday: () => void } = $props();
</script>

<div class="filters">
    <TaskFilters />

    <span class="grow"></span>

    <button class="quiet today" type="button" onclick={ontoday}>Today</button>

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
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }

    .grow {
        flex: 1;
    }

    .today {
        padding: var(--space-1) var(--space-2);
        font-size: var(--text-sm);
        font-weight: 500;
    }
</style>
