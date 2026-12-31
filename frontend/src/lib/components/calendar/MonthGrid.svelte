<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { useActions } from "#lib/calendar/actions.ts";
    import { chipDrag } from "#lib/calendar/drag.svelte.ts";
    import { type CalendarItem, itemsOnDay } from "#lib/calendar/items.ts";
    import { foldItems, weeksOf } from "#lib/calendar/layout.ts";
    import { isInMonthOf, periodTitle, visibleDays } from "#lib/calendar/range.ts";
    import { formatDay, type IsoDate, parseDate } from "@odyssey/mochi/dates.ts";
    import { toneColor } from "#lib/tasks/status.ts";
    import DayItem from "./DayItem.svelte";

    let {
        date,
        items,
        today,
    }: {
        /** A day of the month to show. The grid is the six weeks around it. */
        date: IsoDate;
        items: CalendarItem[];
        today: IsoDate;
    } = $props();

    /** The weekday headings, Monday first. */
    const weekdays = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

    /** How many dots a day shows on a phone before the rest are left to the day view. */
    const maxDots = 4;

    const actions = useActions();

    const weeks = $derived(weeksOf(visibleDays("month", date)));

    /** Returns the color of the dot of an item. */
    function dotColor(item: CalendarItem): string {
        if (item.kind === "task") {
            return toneColor(item.tone);
        }

        return item.direction === "income" ? "var(--success)" : "var(--text-muted)";
    }

    /** Returns the name of a day for a screen reader, such as `Monday 14 December 2026`. */
    function longName(day: IsoDate): string {
        const { year, month, day: dayOfMonth } = parseDate(day);

        return new Date(year, month - 1, dayOfMonth).toLocaleDateString("en-IN", {
            weekday: "long",
            day: "numeric",
            month: "long",
            year: "numeric",
        });
    }
</script>

<div class="month" role="grid" aria-label={periodTitle("month", date)}>
    <div class="row" role="row">
        {#each weekdays as name (name)}
            <div class="weekday" role="columnheader">{name}</div>
        {/each}
    </div>

    {#each weeks as week (week[0])}
        <div class="row" role="row">
            {#each week as day (day)}
                {@const dayItems = itemsOnDay(items, day)}
                {@const folded = foldItems(dayItems)}
                <div
                    class="cell"
                    class:muted={!isInMonthOf(day, date)}
                    class:today={day === today}
                    class:drop={chipDrag.target?.date === day}
                    role="gridcell"
                    aria-label={longName(day)}
                    aria-current={day === today ? "date" : undefined}
                    data-drop-date={day}
                >
                    <div class="head">
                        <button
                            class="number"
                            type="button"
                            aria-label="{formatDay(day)}, {dayItems.length === 0
                                ? 'nothing planned'
                                : `${dayItems.length} ${dayItems.length === 1 ? 'item' : 'items'}`}. Open this day."
                            onclick={() => actions.showDay(day)}
                        >
                            <span class="cap">{parseDate(day).day}</span>
                        </button>
                        <button
                            class="add"
                            type="button"
                            aria-label="Add a task on {formatDay(day)}"
                            title="Add a task on {formatDay(day)}"
                            onclick={() => actions.addTask(day)}
                        >
                            <Plus size={12} aria-hidden="true" />
                        </button>
                    </div>

                    <div class="chips">
                        {#each folded.shown as item (item.key)}
                            <DayItem {item} date={day} />
                        {/each}
                        {#if folded.hidden > 0}
                            <button class="more" type="button" onclick={() => actions.showDay(day)}>
                                +{folded.hidden} more
                            </button>
                        {/if}
                    </div>

                    <!-- On a phone the chips are too small to read, so a day shows dots and the
                         whole cell opens the day. -->
                    <div class="dots" aria-hidden="true">
                        {#each dayItems.slice(0, maxDots) as item (item.key)}
                            <i style:background={dotColor(item)}></i>
                        {/each}
                        {#if dayItems.length > maxDots}
                            <span>+{dayItems.length - maxDots}</span>
                        {/if}
                    </div>
                </div>
            {/each}
        </div>
    {/each}
</div>

<style>
    /* No overflow clipping here: a chip being dragged must stay visible over the other days. */
    .month {
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .row {
        display: grid;
        grid-template-columns: repeat(7, minmax(0, 1fr));
    }

    .row + .row {
        border-top: 1px solid var(--border);
    }

    /* On a phone a day is a small cell with dots for its items. */
    .weekday {
        padding: var(--space-1) 0;
        color: var(--text-muted);
        text-align: center;
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .cell {
        --cell-pad: 0.375rem;
        position: relative;
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: var(--space-1);
        min-width: 0;
        min-height: 4rem;
        padding: var(--space-1);
    }

    .cell + .cell {
        border-left: 1px solid var(--border);
    }

    .cell.muted {
        color: var(--text-muted);
    }

    .cell.muted .chips {
        opacity: 0.7;
    }

    /* Where a dragged task would land. */
    .cell.drop {
        outline: 2px solid var(--accent);
        outline-offset: -2px;
    }

    .head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        min-height: 1.5rem;
    }

    .number {
        min-width: 1.5rem;
        height: 1.5rem;
        padding: 0 var(--space-1);
        border: 0;
        border-radius: 999px;
        background: transparent;
        color: inherit;
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
        cursor: pointer;
    }

    @media (hover: hover) {
        .number:hover {
            background: color-mix(in srgb, var(--text) 8%, transparent);
        }
    }

    .cell.today .number {
        background: var(--now);
        color: var(--accent-text);
        font-weight: 600;
    }

    /* Shown on hover and on focus, so 42 days do not each carry a button all the time. */
    .add {
        display: none;
        opacity: 0;
        align-items: center;
        justify-content: center;
        width: 1.25rem;
        height: 1.25rem;
        padding: 0;
        border: 0;
        border-radius: 5px;
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
    }

    @media (hover: hover) {
        .add:hover {
            background: color-mix(in srgb, var(--text) 8%, transparent);
            color: var(--text);
        }
    }

    .add:active {
        background: color-mix(in srgb, var(--text) 16%, transparent);
        transform: scale(0.92);
    }

    .add:focus-visible {
        opacity: 1;
    }

    @media (hover: hover) {
        .cell:hover .add {
            opacity: 1;
        }
    }

    @media (hover: none) {
        .add {
            opacity: 1;
        }
    }

    .chips {
        display: none;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
    }

    .more {
        padding: 0.0625rem var(--space-1);
        border: 0;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-align: left;
        cursor: pointer;
    }

    @media (hover: hover) {
        .more:hover {
            color: var(--text);
            text-decoration: underline;
        }
    }

    .dots {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: center;
        gap: var(--space-1);
        font-size: var(--text-2xs);
    }

    .dots i {
        width: 6px;
        height: 6px;
        border-radius: 999px;
    }

    /* The day number covers the whole cell, so a tap anywhere opens the day. */
    .number::after {
        content: "";
        position: absolute;
        inset: 0;
    }

    /* On a wide screen each day lists its items as chips, with a button to add one. */
    @media (min-width: 48rem) {
        .weekday {
            padding: var(--space-1) var(--space-2);
            text-align: start;
        }

        .cell {
            align-items: stretch;
            min-height: 7.5rem;
            padding: var(--space-1) var(--cell-pad);
        }

        .number::after {
            content: none;
        }

        .chips {
            display: flex;
        }

        .add {
            display: inline-flex;
        }

        .dots {
            display: none;
        }
    }
</style>
