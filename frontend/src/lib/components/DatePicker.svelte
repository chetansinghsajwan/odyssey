<script lang="ts">
    import { CalendarDate, type DateValue, parseDate } from "@internationalized/date";
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { Calendar, Popover } from "bits-ui";
    import { formatDayWithYear, type IsoDate, todayDate } from "#lib/finance/dates.ts";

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

    let isOpen = $state(false);
    let trigger = $state<HTMLButtonElement | null>(null);

    const today = todayDate();

    /** The calendar speaks dates of its own, so the app's ISO text is converted at this edge. */
    const toDate = (day: IsoDate): CalendarDate | undefined => (day === "" ? undefined : parseDate(day));

    function pick(day: IsoDate) {
        value = day;
        isOpen = false;
        trigger?.focus();
    }
</script>

<div class="date">
    <Popover.Root bind:open={isOpen}>
        <Popover.Trigger bind:ref={trigger} class="trigger" aria-label={label}>
            <span class="text" class:empty={value === ""}>
                {value === "" ? "Pick a date" : formatDayWithYear(value)}
            </span>
            <CalendarDays size={16} aria-hidden="true" />
        </Popover.Trigger>

        <Popover.Portal>
            <Popover.Content class="calendar" sideOffset={4} align="start" aria-label="Choose a date">
                <Calendar.Root
                    type="single"
                    weekStartsOn={1}
                    weekdayFormat="short"
                    fixedWeeks
                    value={toDate(value)}
                    placeholder={toDate(value ?? today) ?? parseDate(today)}
                    minValue={toDate(min)}
                    maxValue={toDate(max)}
                    onValueChange={(next: DateValue | undefined) => next && pick(next.toString())}
                >
                    {#snippet children({ months, weekdays })}
                        <Calendar.Header class="cal-head">
                            <Calendar.PrevButton class="cal-step" aria-label="Previous month">
                                <ChevronLeft size={16} aria-hidden="true" />
                            </Calendar.PrevButton>
                            <Calendar.Heading class="cal-title" />
                            <Calendar.NextButton class="cal-step" aria-label="Next month">
                                <ChevronRight size={16} aria-hidden="true" />
                            </Calendar.NextButton>
                        </Calendar.Header>

                        {#each months as month (month.value.toString())}
                            <Calendar.Grid class="cal-grid">
                                <Calendar.GridHead>
                                    <Calendar.GridRow class="cal-row">
                                        {#each weekdays as weekday (weekday)}
                                            <Calendar.HeadCell class="cal-weekday">{weekday.slice(0, 2)}</Calendar.HeadCell>
                                        {/each}
                                    </Calendar.GridRow>
                                </Calendar.GridHead>
                                <Calendar.GridBody>
                                    {#each month.weeks as week, index (index)}
                                        <Calendar.GridRow class="cal-row">
                                            {#each week as date (date.toString())}
                                                <Calendar.Cell {date} month={month.value} class="cal-cell">
                                                    <Calendar.Day class="cal-day" />
                                                </Calendar.Cell>
                                            {/each}
                                        </Calendar.GridRow>
                                    {/each}
                                </Calendar.GridBody>
                            </Calendar.Grid>
                        {/each}
                    {/snippet}
                </Calendar.Root>

                <div class="cal-foot">
                    <button class="cal-link" type="button" disabled={(min !== "" && today < min) || (max !== "" && today > max)} onclick={() => pick(today)}>Today</button>
                    {#if !required && value !== ""}
                        <button class="cal-link" type="button" onclick={() => pick("")}>Clear</button>
                    {/if}
                </div>
            </Popover.Content>
        </Popover.Portal>
    </Popover.Root>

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

<style>
    .date {
        position: relative;
    }

    :global(.trigger) {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        width: 100%;
        padding: var(--space-2) var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        text-align: left;
        white-space: nowrap;
        cursor: pointer;
    }

    :global(.trigger:focus-visible),
    :global(.trigger[data-state="open"]) {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    :global(.trigger svg) {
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

    :global(.calendar) {
        z-index: 70;
        width: 17.5rem;
        padding: var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-md);
        outline: none;
    }

    :global(.cal-head) {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin-bottom: var(--space-2);
    }

    :global(.cal-title) {
        font-weight: 600;
    }

    :global(.cal-step) {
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
    }

    @media (hover: hover) {
        :global(.cal-step:hover) {
            background: color-mix(in srgb, var(--accent) 10%, transparent);
            color: var(--text);
        }
    }

    :global(.cal-grid) {
        width: 100%;
        border-collapse: separate;
        border-spacing: 2px;
        table-layout: fixed;
    }

    :global(.cal-weekday) {
        padding: var(--space-1) 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 400;
        text-align: center;
    }

    :global(.cal-cell) {
        padding: 0;
        text-align: center;
    }

    :global(.cal-day) {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 100%;
        aspect-ratio: 1;
        border: 1px solid transparent;
        border-radius: 8px;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
        cursor: pointer;
    }

    @media (hover: hover) {
        :global(.cal-day:hover:not([data-selected], [data-disabled])) {
            background: color-mix(in srgb, var(--accent) 10%, transparent);
        }
    }

    :global(.cal-day:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 1px;
    }

    :global(.cal-day[data-outside-month]) {
        color: var(--text-muted);
        opacity: 0.6;
    }

    :global(.cal-day[data-today]) {
        border-color: var(--accent);
    }

    :global(.cal-day[data-selected]) {
        background: var(--accent);
        color: var(--accent-text);
        font-weight: 600;
        opacity: 1;
    }

    :global(.cal-day[data-disabled]) {
        opacity: 0.3;
        cursor: default;
    }

    :global(.cal-foot) {
        display: flex;
        justify-content: space-between;
        margin-top: var(--space-2);
        padding-top: var(--space-2);
        border-top: 1px solid var(--border);
    }

    :global(.cal-link) {
        padding: var(--space-1) var(--space-2);
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--accent);
        font-size: var(--text-md);
        font-weight: 600;
        cursor: pointer;
    }

    @media (hover: hover) {
        :global(.cal-link:hover:not(:disabled)) {
            background: color-mix(in srgb, var(--accent) 10%, transparent);
        }
    }

    :global(.cal-link:disabled) {
        color: var(--text-muted);
        cursor: default;
    }
</style>
