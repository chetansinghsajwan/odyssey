<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import ChartNoAxesGantt from "@lucide/svelte/icons/chart-no-axes-gantt";
    import ListFilter from "@lucide/svelte/icons/list-filter";
    import Plus from "@lucide/svelte/icons/plus";
    import { periodTitle, scales, shiftAnchor } from "#lib/calendar/range.ts";
    import { type CalendarRoute, type CalendarView, todayRoute, withLayer } from "#lib/calendar/route.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";
    import PageHeader from "../PageHeader.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import ViewMenu from "@odyssey/mochi/components/ViewMenu.svelte";

    let {
        route,
        today,
        onchange,
        onnew,
    }: {
        route: CalendarRoute;
        today: IsoDate;
        onchange: (route: CalendarRoute) => void;
        onnew: () => void;
    } = $props();

    const viewOptions = [
        { value: "calendar" as CalendarView, label: "Calendar", icon: CalendarDays },
        { value: "timeline" as CalendarView, label: "Timeline", icon: ChartNoAxesGantt },
    ];

    /** True while the layer filters are unfolded on a phone, where the top bar's filters button folds them. */
    let areFiltersOpen = $state(false);

    const layers = [
        { key: "tasks", label: "Tasks" },
        { key: "transactions", label: "Transactions" },
    ] as const;

    const isCalendar = $derived(route.view === "calendar");
    const unit = $derived(route.scale);

    /** Moves the period back or forward by one month, week or day. */
    function step(direction: -1 | 1) {
        onchange({ ...route, date: shiftAnchor(route.scale, route.date, direction) });
    }
</script>

<PageHeader title="Calendar">
    {#snippet views()}
        <Segmented
            options={viewOptions}
            value={route.view}
            label="View"
            onchange={(view) => onchange({ ...route, view })}
        />
    {/snippet}

    {#snippet phoneTools()}
        <button
            class="round"
            class:on={areFiltersOpen}
            type="button"
            aria-label="Filters"
            aria-expanded={areFiltersOpen}
            onclick={() => (areFiltersOpen = !areFiltersOpen)}
        >
            <ListFilter size={20} aria-hidden="true" />
        </button>
        <ViewMenu options={viewOptions} value={route.view} onselect={(view) => onchange({ ...route, view })} />
    {/snippet}

    {#snippet actions()}
        <button type="button" onclick={onnew}>
            <Plus size={16} aria-hidden="true" />
            <span class="action-label">New task</span>
        </button>
    {/snippet}
</PageHeader>

<div class="bar controls">
    {#if isCalendar}
        <div class="period">
            <button class="quiet today" type="button" onclick={() => onchange(todayRoute(route, today))}>
                Today
            </button>
            <button class="icon-button" type="button" aria-label="Previous {unit}" onclick={() => step(-1)}>
                <ChevronLeft size={16} aria-hidden="true" />
            </button>
            <button class="icon-button" type="button" aria-label="Next {unit}" onclick={() => step(1)}>
                <ChevronRight size={16} aria-hidden="true" />
            </button>
            <h2 aria-live="polite">{periodTitle(route.scale, route.date)}</h2>
        </div>

        <Segmented
            options={scales}
            value={route.scale}
            label="Calendar scale"
            onchange={(scale) => onchange({ ...route, scale })}
        />
    {/if}

    <span class="grow"></span>

    <div class="layers" class:open={areFiltersOpen} role="group" aria-label="Show on the calendar">
        {#each layers as layer (layer.key)}
            <button
                class="layer"
                class:on={route.layers[layer.key]}
                type="button"
                aria-pressed={route.layers[layer.key]}
                onclick={() => onchange(withLayer(route, layer.key, !route.layers[layer.key]))}
            >
                {#if route.layers[layer.key]}
                    <Check size={12} aria-hidden="true" />
                {/if}
                {layer.label}
            </button>
        {/each}
    </div>
</div>

<style>
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }

    h2 {
        min-width: 0;
        margin: 0 0 0 var(--space-2);
        font-size: var(--text-md);
    }

    .grow {
        display: none;
        flex: 1;
    }

    .period {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
    }

    .today {
        font-size: var(--text-sm);
    }

    /* On a phone the layer filters fold away behind the filters button in the top bar. */
    .layers {
        display: none;
        gap: var(--space-1);
    }

    .layers.open {
        display: flex;
        width: 100%;
    }

    .layer {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-3);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-sm);
        cursor: pointer;
    }

    .layer.on {
        border-color: var(--accent);
        color: var(--accent);
    }

    @media (pointer: coarse) {
        .layer {
            min-height: 2.75rem;
        }
    }

    @media (min-width: 48rem) {
        .bar {
            gap: var(--space-3);
        }

        h2 {
            min-width: 9rem;
        }

        .grow {
            display: block;
        }

        .period {
            flex-wrap: nowrap;
        }

        .layers,
        .layers.open {
            display: flex;
            width: auto;
        }
    }
</style>
