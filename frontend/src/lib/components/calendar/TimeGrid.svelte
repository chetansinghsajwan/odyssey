<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { onMount } from "svelte";
    import { useActions } from "#lib/calendar/actions.ts";
    import { chipDrag } from "#lib/calendar/drag.svelte.ts";
    import { type CalendarItem, isTimed, itemsOnDay } from "#lib/calendar/items.ts";
    import {
        hourHeight,
        initialScrollMinute,
        offsetOfMinute,
        placeBlocks,
    } from "#lib/calendar/layout.ts";
    import { isWeekend, type Scale, visibleDays, weekdayIndex } from "#lib/calendar/range.ts";
    import { minuteOfDay, minutesPerDay } from "#lib/calendar/time.ts";
    import { formatDay, type IsoDate, parseDate } from "@odyssey/mochi/dates.ts";
    import DayItem from "./DayItem.svelte";
    import TaskChip from "./TaskChip.svelte";

    let {
        scale,
        date,
        items,
        today,
    }: {
        scale: Exclude<Scale, "month">;
        date: IsoDate;
        items: CalendarItem[];
        today: IsoDate;
    } = $props();

    /** The weekday names, Monday first. */
    const weekdays = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

    /** The hours down the left edge. */
    const hours = Array.from({ length: 24 }, (_, hour) => hour);

    const actions = useActions();

    let scroller = $state<HTMLDivElement>();
    let nowMinute = $state(minuteOfDay(new Date()));

    const columns = $derived(
        visibleDays(scale, date).map((day) => {
            const all = itemsOnDay(items, day);
            const timed = all.filter(isTimed);
            const placed = placeBlocks(
                timed.map((item) => ({
                    key: item.key,
                    startMinute: item.startMinute,
                    endMinute: item.endMinute,
                })),
            );

            return {
                day,
                allDay: all.filter((item) => !isTimed(item)),
                blocks: timed.map((item) => ({
                    item,
                    placed: placed.find((block) => block.key === item.key)!,
                })),
            };
        }),
    );

    // Scroll to the first task of the visible days, or the morning, and keep the clock line moving.
    onMount(() => {
        const starts = columns.flatMap((column) =>
            column.blocks.map((block) => ({
                key: block.item.key,
                startMinute: block.item.startMinute,
                endMinute: block.item.endMinute,
            })),
        );

        if (scroller) {
            scroller.scrollTop = offsetOfMinute(initialScrollMinute(starts));
        }

        const timer = setInterval(() => (nowMinute = minuteOfDay(new Date())), 60_000);

        return () => clearInterval(timer);
    });
</script>

<div class="scroller" bind:this={scroller}>
    <div class="grid" class:wide={scale === "week"} style:--columns={columns.length}
        style:--hour="{hourHeight}px"
    >
        <div class="top">
            <div class="head">
                <span class="corner"></span>
                {#each columns as column (column.day)}
                    <div
                        class="dayhead"
                        class:today={column.day === today}
                        class:drop={chipDrag.target?.date === column.day}
                    >
                        <span class="weekday">{weekdays[weekdayIndex(column.day)]}</span>
                        <span class="number"><span class="cap">{parseDate(column.day).day}</span></span>
                        <button
                            class="add"
                            type="button"
                            aria-label="Add a task on {formatDay(column.day)}"
                            title="Add a task on {formatDay(column.day)}"
                            onclick={() => actions.addTask(column.day)}
                        >
                            <Plus size={12} aria-hidden="true" />
                        </button>
                    </div>
                {/each}
            </div>

            <div class="head allday">
                <span class="axis-label">All day</span>
                {#each columns as column (column.day)}
                    <div
                        class="allday-cell"
                        class:drop={chipDrag.target?.date === column.day}
                        role="group"
                        aria-label="All day on {formatDay(column.day)}"
                        data-drop-date={column.day}
                    >
                        {#each column.allDay as item (item.key)}
                            <DayItem {item} date={column.day} />
                        {/each}
                    </div>
                {/each}
            </div>
        </div>

        <div class="body" style:height="{hours.length * hourHeight}px">
            <div class="axis" aria-hidden="true">
                {#each hours.slice(1) as hour (hour)}
                    <span style:top="{offsetOfMinute(hour * 60)}px">{hour}:00</span>
                {/each}
            </div>

            {#each columns as column (column.day)}
                <div
                    class="column"
                    class:weekend={isWeekend(column.day)}
                    class:drop={chipDrag.target?.date === column.day}
                    role="group"
                    aria-label="Tasks on {formatDay(column.day)}"
                    data-drop-date={column.day}
                    data-hour-height={hourHeight}
                >
                    {#each column.blocks as block (block.item.key)}
                        <TaskChip item={block.item} date={column.day} placed={block.placed} />
                    {/each}

                    {#if column.day === today && nowMinute < minutesPerDay}
                        <i class="now" style:top="{offsetOfMinute(nowMinute)}px"></i>
                    {/if}
                </div>
            {/each}
        </div>
    </div>
</div>

<style>
    /* The days scroll sideways on a phone, and the hours scroll down. */
    .scroller {
        max-height: min(70dvh, 46rem);
        overflow: auto;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .grid {
        --axis: 3.25rem;
        --cell-pad: 0.25rem;
        min-width: 100%;
    }

    .grid.wide {
        min-width: 44rem;
    }

    /* The day names and the all-day strip stay in view while the hours scroll. */
    .top {
        position: sticky;
        top: 0;
        z-index: 4;
        background: var(--surface);
        border-bottom: 1px solid var(--border);
    }

    .head {
        display: grid;
        grid-template-columns: var(--axis) repeat(var(--columns), minmax(0, 1fr));
    }

    .corner {
        display: block;
    }

    .dayhead {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border-left: 1px solid var(--border);
        font-size: var(--text-sm);
    }

    .weekday {
        color: var(--text-muted);
    }

    .number {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        min-width: 1.5rem;
        height: 1.5rem;
        border-radius: 999px;
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
    }

    .dayhead.today .number {
        background: var(--now);
        color: var(--accent-text);
        font-weight: 600;
    }

    .add {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 1.25rem;
        height: 1.25rem;
        margin-left: auto;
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

    .allday {
        border-top: 1px solid var(--border);
    }

    .axis-label {
        padding: var(--space-1) var(--space-1) 0 0;
        color: var(--text-muted);
        font-size: var(--text-2xs);
        text-align: right;
    }

    .allday-cell {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
        min-height: 2rem;
        padding: var(--space-1) var(--cell-pad);
        border-left: 1px solid var(--border);
    }

    .drop {
        outline: 2px solid var(--accent);
        outline-offset: -2px;
    }

    .body {
        position: relative;
        display: grid;
        grid-template-columns: var(--axis) repeat(var(--columns), minmax(0, 1fr));
    }

    .axis {
        position: relative;
    }

    .axis span {
        position: absolute;
        right: 0.375rem;
        transform: translateY(-50%);
        color: var(--text-muted);
        font-size: var(--text-2xs);
        font-variant-numeric: tabular-nums;
    }

    /* An hour is one line: the background draws them, so a day has no 24 elements. */
    .column {
        position: relative;
        border-left: 1px solid var(--border);
        background-image: repeating-linear-gradient(
            to bottom,
            transparent 0,
            transparent calc(var(--hour) - 1px),
            var(--border) calc(var(--hour) - 1px),
            var(--border) var(--hour)
        );
    }

    .column.weekend {
        background-color: color-mix(in srgb, var(--text) 3%, transparent);
    }

    /* The current time, in today's column. */
    .now {
        position: absolute;
        right: 0;
        left: 0;
        z-index: 2;
        height: 0;
        border-top: 2px solid var(--danger);
        pointer-events: none;
    }
</style>
