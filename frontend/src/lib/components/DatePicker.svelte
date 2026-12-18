<script lang="ts">
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { tick } from "svelte";
    import { visibleDays } from "#lib/calendar/range.ts";
    import { isWithin, moveFocus } from "#lib/date-pick.ts";
    import {
        addMonthsToDate,
        formatDayWithYear,
        formatMonth,
        type IsoDate,
        monthOf,
        todayDate,
        weekdayOf,
    } from "#lib/finance/dates.ts";
    import { placePopover } from "#lib/popover.ts";

    let {
        value = $bindable(""),
        min = "",
        max = "",
        required = false,
        label,
    }: {
        /** The chosen date, or an empty text for none. */
        value: IsoDate;
        min?: IsoDate;
        max?: IsoDate;
        /** A form will not send without a date. */
        required?: boolean;
        /** The name a screen reader announces, when the picker has no label around it. */
        label?: string;
    } = $props();

    const id = $props.id();

    let trigger = $state<HTMLButtonElement>();
    let popover = $state<HTMLDivElement>();
    let isOpen = $state(false);

    /** Any day of the month on show, and the day the keyboard is on. */
    let view = $state<IsoDate>(todayDate());
    let focused = $state<IsoDate>(todayDate());

    const today = todayDate();
    const days = $derived(visibleDays("month", view));
    const weekdays = $derived(days.slice(0, 7).map((day) => weekdayOf(day).slice(0, 2)));

    /** Puts the keyboard on a day, showing its month. */
    async function focusDay(day: IsoDate) {
        focused = day;

        if (monthOf(day) !== monthOf(view)) {
            view = day;
        }

        await tick();
        popover?.querySelector<HTMLButtonElement>(`[data-date="${day}"]`)?.focus();
    }

    /** Starts on the chosen day, or today, or the nearest day inside the limits. */
    async function opened() {
        if (!popover || !trigger) {
            return;
        }

        const start = value !== "" ? value : today;
        const inside = isWithin(start, min, max) ? start : min !== "" && start < min ? min : max;

        view = inside;
        placePopover(popover, trigger);
        await focusDay(inside);
        placePopover(popover, trigger);
    }

    function close() {
        popover?.hidePopover();
        trigger?.focus();
    }

    function pick(day: IsoDate) {
        value = day;
        close();
    }

    function clear() {
        value = "";
        close();
    }

    function gridKeydown(event: KeyboardEvent) {
        const next = moveFocus(focused, event.key);

        if (next !== null) {
            event.preventDefault();

            if (isWithin(next, min, max)) {
                void focusDay(next);
            }
        }
    }

    function popoverKeydown(event: KeyboardEvent) {
        // Keys inside the picker belong to it: they must not reach the page's own shortcuts.
        event.stopPropagation();

        if (event.key === "Escape") {
            event.preventDefault();
            close();
        }
    }

    function windowMoved(event: Event) {
        if (isOpen && !popover?.contains(event.target as Node)) {
            popover?.hidePopover();
        }
    }
</script>

<svelte:window onresize={windowMoved} onscrollcapture={windowMoved} />

<div class="date">
    <button
        bind:this={trigger}
        class="trigger"
        type="button"
        popovertarget="{id}-calendar"
        aria-haspopup="dialog"
        aria-expanded={isOpen}
        aria-label={label}
    >
        <span class="text" class:empty={value === ""}>
            {value === "" ? "Pick a date" : formatDayWithYear(value)}
        </span>
        <CalendarDays size={16} aria-hidden="true" />
    </button>

    <!-- The browser checks a required date through this hidden field, which sends focus to the button. -->
    <input
        class="proxy"
        type="text"
        tabindex="-1"
        aria-hidden="true"
        {required}
        {value}
        onfocus={() => trigger?.focus()}
        oninput={() => {}}
    />
</div>

<div
    bind:this={popover}
    id="{id}-calendar"
    class="calendar"
    popover="auto"
    role="dialog"
    aria-label="Choose a date"
    tabindex="-1"
    onkeydown={popoverKeydown}
    ontoggle={(event) => {
        isOpen = event.newState === "open";

        if (isOpen) {
            void opened();
        }
    }}
>
    <div class="head">
        <button class="step" type="button" aria-label="Previous month" onclick={() => (view = addMonthsToDate(view, -1))}>
            <ChevronLeft size={16} aria-hidden="true" />
        </button>
        <span class="title" aria-live="polite">{formatMonth(monthOf(view))}</span>
        <button class="step" type="button" aria-label="Next month" onclick={() => (view = addMonthsToDate(view, 1))}>
            <ChevronRight size={16} aria-hidden="true" />
        </button>
    </div>

    <!-- The arrow keys move between days, so the grid takes the key presses of its buttons. -->
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="grid" role="grid" tabindex="-1" aria-label={formatMonth(monthOf(view))} onkeydown={gridKeydown}>
        {#each weekdays as weekday (weekday)}
            <span class="weekday" role="columnheader">{weekday}</span>
        {/each}

        {#each days as day (day)}
            <button
                class="day"
                class:outside={monthOf(day) !== monthOf(view)}
                class:today={day === today}
                class:selected={day === value}
                type="button"
                role="gridcell"
                data-date={day}
                tabindex={day === focused ? 0 : -1}
                aria-selected={day === value}
                aria-current={day === today ? "date" : undefined}
                disabled={!isWithin(day, min, max)}
                onclick={() => pick(day)}
            >
                {Number(day.slice(8))}
            </button>
        {/each}
    </div>

    <div class="foot">
        <button class="link" type="button" disabled={!isWithin(today, min, max)} onclick={() => pick(today)}>Today</button>
        {#if !required && value !== ""}
            <button class="link" type="button" onclick={clear}>Clear</button>
        {/if}
    </div>
</div>

<style>
    .date {
        position: relative;
    }

    .trigger {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.5rem;
        width: 100%;
        padding: 0.5rem 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        text-align: left;
        white-space: nowrap;
        cursor: pointer;
    }

    .trigger:focus-visible,
    .trigger[aria-expanded="true"] {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    .trigger :global(svg) {
        flex: none;
        color: var(--text-muted);
    }

    .text.empty {
        color: var(--text-muted);
    }

    .proxy {
        position: absolute;
        bottom: 0;
        left: 0;
        width: 100%;
        height: 1px;
        padding: 0;
        border: 0;
        opacity: 0;
        pointer-events: none;
    }

    /* The calendar is a popover, which the browser draws above the page. The rest resets its plain look. */
    .calendar {
        position: fixed;
        inset: auto;
        margin: 0;
        padding: 0.75rem;
        width: 17.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-md);
    }

    .calendar:popover-open {
        animation: calendar-in var(--slide);
    }

    @keyframes calendar-in {
        from {
            opacity: 0;
            transform: translateY(-4px);
        }
    }

    .head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin-bottom: 0.5rem;
    }

    .title {
        font-weight: 600;
    }

    .step {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 1.875rem;
        height: 1.875rem;
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms ease-out;
    }

    .step:hover {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
        color: var(--text);
    }

    .step:active {
        background: color-mix(in srgb, var(--accent) 22%, transparent);
        transform: scale(0.92);
    }

    .grid {
        display: grid;
        grid-template-columns: repeat(7, 1fr);
        gap: 2px;
    }

    .weekday {
        padding: 0.25rem 0;
        color: var(--text-muted);
        font-size: var(--text-xs);
        text-align: center;
    }

    .day {
        aspect-ratio: 1;
        border: 1px solid transparent;
        border-radius: 8px;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
        cursor: pointer;
    }

    .day:hover:not(:disabled, .selected) {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
    }

    .day:focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 1px;
    }

    .day.outside {
        color: var(--text-muted);
        opacity: 0.6;
    }

    .day.today {
        border-color: var(--accent);
    }

    .day.selected {
        background: var(--accent);
        color: var(--accent-text);
        font-weight: 600;
        opacity: 1;
    }

    .day:disabled {
        opacity: 0.3;
        cursor: default;
    }

    .foot {
        display: flex;
        justify-content: space-between;
        margin-top: 0.5rem;
        padding-top: 0.5rem;
        border-top: 1px solid var(--border);
    }

    .link {
        padding: 0.25rem 0.5rem;
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--accent);
        font-size: var(--text-md);
        font-weight: 600;
        cursor: pointer;
    }

    .link:hover:not(:disabled) {
        background: color-mix(in srgb, var(--accent) 10%, transparent);
    }

    .link:disabled {
        color: var(--text-muted);
        cursor: default;
    }
</style>
