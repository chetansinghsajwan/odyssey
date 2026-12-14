<script lang="ts">
    import { board } from "#lib/session/current.ts";
    import { ganttState } from "#lib/gantt/state.svelte.ts";
    import { zooms } from "#lib/gantt/scale.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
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
</script>

<div class="filters">
    <FilterToggle label="Assignee" valueText="Me" bind:pressed={ganttState.filter.assigneeMe} />
    <FilterSelect label="Status" bind:value={ganttState.filter.statusId} options={statusOptions} />
    <FilterSelect label="Tag" bind:value={ganttState.filter.tagId} options={tagOptions} />

    <span class="grow"></span>

    <button class="button button-quiet today" type="button" onclick={ontoday}>Today</button>

    <div class="zoom" role="group" aria-label="Zoom">
        {#each zooms as zoom (zoom.value)}
            <button
                type="button"
                class:on={ganttState.zoom === zoom.value}
                aria-pressed={ganttState.zoom === zoom.value}
                onclick={() => (ganttState.zoom = zoom.value)}
            >
                {zoom.label}
            </button>
        {/each}
    </div>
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

    .zoom {
        display: flex;
        gap: 2px;
        padding: 2px;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
    }

    .zoom button {
        padding: 0.125rem 0.625rem;
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-xs);
        cursor: pointer;
    }

    @media (pointer: coarse) {
        .zoom button {
            min-height: 2.25rem;
        }
    }

    .zoom button.on {
        background: color-mix(in srgb, var(--accent) 16%, transparent);
        color: var(--accent);
        font-weight: 600;
    }
</style>
