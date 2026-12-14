<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import Plus from "@lucide/svelte/icons/plus";
    import { periodTitle, scales, shiftAnchor } from "#lib/calendar/range.ts";
    import { type CalendarRoute, type CalendarView, todayRoute, withLayer } from "#lib/calendar/route.ts";
    import type { IsoDate } from "#lib/finance/dates.ts";
    import Segmented from "../finance/Segmented.svelte";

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

    const views: { value: CalendarView; label: string }[] = [
        { value: "calendar", label: "Calendar" },
        { value: "timeline", label: "Timeline" },
    ];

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

<div class="bar">
    <h1>Calendar</h1>

    <Segmented
        options={views}
        value={route.view}
        label="View"
        onchange={(view) => onchange({ ...route, view })}
    />

    <span class="grow"></span>

    <button class="button add" type="button" onclick={onnew}>
        <Plus size={16} aria-hidden="true" />
        New task
    </button>
</div>

<div class="bar controls">
    {#if isCalendar}
        <div class="period">
            <button class="button button-quiet today" type="button" onclick={() => onchange(todayRoute(route, today))}>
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

    <div class="layers" role="group" aria-label="Show on the calendar">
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
        gap: 0.75rem;
        margin-bottom: 0.75rem;
    }

    h1 {
        margin: 0;
        margin-right: 0.75rem;
        font-size: var(--text-lg);
    }

    h2 {
        min-width: 9rem;
        margin: 0 0 0 0.5rem;
        font-size: var(--text-base);
    }

    .grow {
        flex: 1;
    }

    .period {
        display: flex;
        align-items: center;
        gap: 0.375rem;
    }

    .today,
    .add {
        font-size: var(--text-sm);
    }

    .layers {
        display: flex;
        gap: 0.375rem;
    }

    .layer {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.75rem;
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
            min-height: 2.25rem;
        }
    }

    @media (max-width: 48rem) {
        .controls {
            gap: 0.5rem;
        }

        .period {
            flex-wrap: wrap;
        }

        h2 {
            min-width: 0;
        }
    }
</style>
