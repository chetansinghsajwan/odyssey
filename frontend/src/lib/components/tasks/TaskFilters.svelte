<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import { MediaQuery } from "svelte/reactivity";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { anyValue } from "#lib/tasks/filters.ts";
    import { priorityName, priorityOrder } from "#lib/tasks/grouping.ts";
    import { listState } from "#lib/tasks/list-state.svelte.ts";
    import { orderedStatuses } from "#lib/tasks/status.ts";
    import FilterSelect from "@odyssey/mochi/components/FilterSelect.svelte";
    import FilterToggle from "@odyssey/mochi/components/FilterToggle.svelte";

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

    /** True on a phone, where the filters open in a bottom sheet instead of the toolbar row. */
    const isPhone = new MediaQuery("max-width: 48rem", false);

    const projectChoices = $derived([
        { value: anyValue, label: "Any" },
        ...projectOptions(projects.items, { all: true }).slice(1),
    ]);
</script>

{#snippet fields()}
    <FilterToggle label="Assignee" valueText="Me" bind:pressed={listState.filter.assigneeMe} />
    <FilterSelect label="Status" bind:value={listState.filter.statusId} options={statusOptions} />
    <FilterSelect label="Priority" bind:value={listState.filter.priority} options={priorityOptions} />
    <FilterSelect label="Tag" bind:value={listState.filter.tagId} options={tagOptions} />
    <FilterSelect label="Project" bind:value={listState.filter.projectId} options={projectChoices} />
    {@render extra?.()}
{/snippet}

<!-- The filters of the board, the list and the Gantt chart. They share one state, so a switch of view keeps them.
     On a phone they open in a bottom sheet from the filters button in the header. -->
{#if !isPhone.current}
    <div class="fields">{@render fields()}</div>
{:else if listState.areFiltersOpen}
    <Dialog label="Filters" dismissOnOutside onclose={() => (listState.areFiltersOpen = false)}>
        <DialogHeader>
            {#snippet left()}
                <Button round icon={X} label="Close the filters" onclick={() => (listState.areFiltersOpen = false)} />
            {/snippet}
        </DialogHeader>
        <h2 class="sheet-title">Filters</h2>
        <div class="sheet-fields">{@render fields()}</div>
    </Dialog>
{/if}

<style>
    /* On a wide screen the chips sit in the toolbar row as if there were no wrapper. */
    .fields {
        display: contents;
    }

    .sheet-title {
        margin: 0;
        padding: var(--space-2) var(--space-4) 0;
        font-size: var(--text-lg);
    }

    /* In the sheet the chips wrap in a roomy row, with the finger-sized height touch needs. */
    .sheet-fields {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-3);
        padding: var(--space-4) var(--space-4) max(var(--space-8), env(safe-area-inset-bottom));
    }

    .sheet-fields :global(:is(.select.as-chip, .chip)) {
        min-height: 2.75rem;
        padding-inline: var(--space-3);
        font-size: var(--text-md);
    }
</style>
